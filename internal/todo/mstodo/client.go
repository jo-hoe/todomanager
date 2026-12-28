package mstodo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/jo-hoe/todomanager/internal/todo"
	"github.com/jo-hoe/todomanager/internal/todo/mstodo/dto"
)

const defaultBaseURL = "https://graph.microsoft.com/v1.0"

// Config holds the connection settings for the Microsoft Graph To Do client.
type Config struct {
	// BaseURL is the root URL of the Microsoft Graph API.
	// Defaults to https://graph.microsoft.com/v1.0 if empty.
	// Override in tests or E2E to point at the mock server.
	BaseURL string
	// TokenURL is the base URL for the OAuth2 token endpoints.
	// Defaults to https://login.microsoftonline.com if empty.
	// Override in tests to point at the token mock.
	TokenURL string
}

// cachedTask holds the full task data needed to recreate a task during a move.
type cachedTask struct {
	listID string
	raw    dto.Task
}

// Client implements todo.Client against the Microsoft Graph To Do API v1.
// It is safe for use in a single-goroutine CronJob context.
type Client struct {
	baseURL    string
	httpClient *http.Client
	// taskCache maps task ID -> full task data, populated during ListTasks.
	// Required for MoveTask which must recreate the task in the target list.
	taskCache map[string]cachedTask
}

// New constructs a Client. The OAuth2 HTTP client is built from the credentials
// and handles token refresh automatically.
func New(cfg Config, creds Credentials) (*Client, error) {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = defaultBaseURL
	}

	httpClient, err := newHTTPClient(context.Background(), cfg, creds)
	if err != nil {
		return nil, fmt.Errorf("mstodo: build http client: %w", err)
	}

	return &Client{
		baseURL:    base,
		httpClient: httpClient,
		taskCache:  make(map[string]cachedTask),
	}, nil
}

// ListTasks returns all tasks in the given list (project), following OData nextLink
// pagination. Each task is mapped to the domain Task type with the list ID set as
// ProjectID. The full raw task is cached so MoveTask can recreate it.
func (c *Client) ListTasks(ctx context.Context, listID string) ([]todo.Task, error) {
	url := fmt.Sprintf("%s/me/todo/lists/%s/tasks", c.baseURL, listID)
	var all []todo.Task
	for url != "" {
		var page dto.TaskList
		if err := c.do(ctx, http.MethodGet, url, nil, &page); err != nil {
			return nil, fmt.Errorf("mstodo: list tasks in %s: %w", listID, err)
		}
		for _, t := range page.Value {
			c.taskCache[t.ID] = cachedTask{listID: listID, raw: t}
			all = append(all, mapTask(t, listID))
		}
		if page.ODataNextLink != nil {
			url = *page.ODataNextLink
		} else {
			url = ""
		}
	}
	return all, nil
}

// MoveTask moves a task to a different list via a fail-safe create-then-delete:
// the task is created in the target list first; the original is deleted only
// after the create succeeds. If the create fails the original is untouched.
// If the delete fails the task exists in both lists; the next run will not
// duplicate it because ListTasks only reads from the source list.
//
// Note: the recreated task receives a new id and loses fields not tracked
// by todomanager (categories, reminders, checklist items, linked resources).
func (c *Client) MoveTask(ctx context.Context, taskID, targetListID string) error {
	cached, ok := c.taskCache[taskID]
	if !ok {
		return fmt.Errorf("mstodo: move task %s: not found in task cache (call ListTasks first): %w",
			taskID, todo.ErrTaskNotCached)
	}

	createURL := fmt.Sprintf("%s/me/todo/lists/%s/tasks", c.baseURL, targetListID)
	createBody := dto.CreateRequest{
		Title:       cached.raw.Title,
		Body:        cached.raw.Body,
		DueDateTime: cached.raw.DueDateTime,
		Importance:  cached.raw.Importance,
		Status:      cached.raw.Status,
	}
	var created dto.Task
	if err := c.do(ctx, http.MethodPost, createURL, createBody, &created); err != nil {
		return fmt.Errorf("mstodo: move task %s: create in target list %s: %w",
			taskID, targetListID, err)
	}

	deleteURL := fmt.Sprintf("%s/me/todo/lists/%s/tasks/%s", c.baseURL, cached.listID, taskID)
	if err := c.do(ctx, http.MethodDelete, deleteURL, nil, nil); err != nil {
		return fmt.Errorf(
			"mstodo: move task %s: task created in %s (new id %s) but delete from %s failed"+
				" — task now exists in both lists (safe to retry): %w",
			taskID, targetListID, created.ID, cached.listID, err)
	}

	delete(c.taskCache, taskID)
	return nil
}

// UpdateTask updates the task's title via PATCH.
func (c *Client) UpdateTask(ctx context.Context, taskID string, update todo.TaskUpdate) error {
	cached, ok := c.taskCache[taskID]
	if !ok {
		return fmt.Errorf("mstodo: update task %s: not found in task cache (call ListTasks first): %w",
			taskID, todo.ErrTaskNotCached)
	}
	body := dto.UpdateRequest{Title: update.Content}
	endpoint := fmt.Sprintf("%s/me/todo/lists/%s/tasks/%s", c.baseURL, cached.listID, taskID)
	if err := c.do(ctx, http.MethodPatch, endpoint, body, nil); err != nil {
		return fmt.Errorf("mstodo: update task %s: %w", taskID, err)
	}
	return nil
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

// mapTask converts a Graph dto.Task to the domain todo.Task.
// ProjectID is set from the list ID since it is not in the task JSON itself.
func mapTask(t dto.Task, listID string) todo.Task {
	return todo.Task{
		ID:                  t.ID,
		ProjectID:           listID,
		Content:             t.Title,
		HasDueDate:          t.DueDateTime != nil,
		IsLocationTriggered: false, // MS To Do has no geo/location reminder concept
	}
}
