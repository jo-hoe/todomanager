// Package todoist provides a Client implementation for the Todoist unified API v1.
package todoist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jo-hoe/todomanager/internal/todo"
	"github.com/jo-hoe/todomanager/internal/todoist/wire"
)

const defaultBaseURL = "https://api.todoist.com"

// Config holds the configuration for the Todoist client.
type Config struct {
	// BaseURL is the root URL of the Todoist API.
	// Defaults to https://api.todoist.com if empty.
	// Override in tests or E2E to point at the mock server.
	BaseURL string
}

// Client implements todo.Client against the Todoist unified API v1.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// parseBase validates and normalises a base URL.
func parseBase(rawURL string) (string, error) {
	if rawURL == "" {
		rawURL = defaultBaseURL
	}
	rawURL = strings.TrimRight(rawURL, "/")
	if _, err := url.ParseRequestURI(rawURL); err != nil {
		return "", fmt.Errorf("todoist: invalid base URL %q: %w", rawURL, err)
	}
	return rawURL, nil
}

// New constructs a Client for token-based authentication. The token is injected
// via a RoundTripper and is never stored in a URL or logged.
// Returns an error if BaseURL is invalid.
func New(cfg Config, token string) (*Client, error) {
	base, err := parseBase(cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	hc := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &bearerTransport{
			token: token,
			base:  http.DefaultTransport,
		},
	}
	return &Client{baseURL: base, httpClient: hc}, nil
}

// NewWithHTTPClient constructs a Client using a pre-built *http.Client, which
// may be an OAuth2 auto-refreshing client. Use this for oauth auth mode.
// Returns an error if BaseURL is invalid.
func NewWithHTTPClient(cfg Config, httpClient *http.Client) (*Client, error) {
	base, err := parseBase(cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	return &Client{baseURL: base, httpClient: httpClient}, nil
}

// ListTasks returns all tasks in sourceProjectID.
// It performs two bulk paginated fetches (tasks + location reminders) and
// joins them in memory to populate Task.IsLocationTriggered — avoiding N+1 calls.
func (c *Client) ListTasks(ctx context.Context, sourceProjectID string) ([]todo.Task, error) {
	wireTasks, err := c.fetchAllTasks(ctx, sourceProjectID)
	if err != nil {
		return nil, err
	}
	reminderIDs, err := c.fetchLocationReminderIDs(ctx)
	if err != nil {
		return nil, err
	}
	tasks := make([]todo.Task, 0, len(wireTasks))
	for _, wt := range wireTasks {
		_, hasReminder := reminderIDs[wt.ID]
		tasks = append(tasks, todo.Task{
			ID:                  wt.ID,
			ProjectID:           wt.ProjectID,
			Content:             wt.Content,
			HasDueDate:          wt.Due != nil,
			IsLocationTriggered: hasReminder,
		})
	}
	return tasks, nil
}

// MoveTask moves taskID into targetProjectID.
func (c *Client) MoveTask(ctx context.Context, taskID, targetProjectID string) error {
	body := wire.MoveRequest{ProjectID: targetProjectID}
	endpoint := fmt.Sprintf("%s/api/v1/tasks/%s/move", c.baseURL, taskID)
	return c.do(ctx, http.MethodPost, endpoint, body, nil)
}

// UpdateTask updates mutable fields of a task via POST /api/v1/tasks/{id}.
// Only non-empty fields in update are sent; omitted fields are left unchanged.
func (c *Client) UpdateTask(ctx context.Context, taskID string, update todo.TaskUpdate) error {
	body := wire.UpdateRequest{Content: update.Content}
	endpoint := fmt.Sprintf("%s/api/v1/tasks/%s", c.baseURL, taskID)
	return c.do(ctx, http.MethodPost, endpoint, body, nil)
}

// fetchAllTasks pages through GET /api/v1/tasks for the given project.
func (c *Client) fetchAllTasks(ctx context.Context, projectID string) ([]wire.Task, error) {
	var all []wire.Task
	params := url.Values{
		"project_id": {projectID},
		"limit":      {"200"},
	}
	endpoint := fmt.Sprintf("%s/api/v1/tasks", c.baseURL)
	for {
		var page wire.TaskList
		if err := c.do(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil, &page); err != nil {
			return nil, fmt.Errorf("list tasks: %w", err)
		}
		all = append(all, page.Results...)
		if page.NextCursor == nil {
			break
		}
		params.Set("cursor", *page.NextCursor)
	}
	return all, nil
}

// fetchLocationReminderIDs pages through GET /api/v1/location_reminders and
// returns a set of task IDs that have a location reminder.
func (c *Client) fetchLocationReminderIDs(ctx context.Context) (map[string]struct{}, error) {
	ids := make(map[string]struct{})
	params := url.Values{"limit": {"200"}}
	endpoint := fmt.Sprintf("%s/api/v1/location_reminders", c.baseURL)
	for {
		var page wire.ReminderList
		if err := c.do(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil, &page); err != nil {
			return nil, fmt.Errorf("list location reminders: %w", err)
		}
		for _, r := range page.Results {
			ids[r.ItemID] = struct{}{}
		}
		if page.NextCursor == nil {
			break
		}
		params.Set("cursor", *page.NextCursor)
	}
	return ids, nil
}

// do executes an HTTP request. If body is non-nil it is JSON-encoded and sent.
// If out is non-nil the response body is JSON-decoded into it.
func (c *Client) do(ctx context.Context, method, rawURL string, body, out any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http %s %s: %w", method, rawURL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("http %s %s: unexpected status %d", method, rawURL, resp.StatusCode)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}
