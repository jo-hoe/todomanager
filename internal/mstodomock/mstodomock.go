// Package mstodomock provides a Microsoft Graph To Do API stub for integration and E2E testing.
// It implements a subset of the Graph To Do API and the OAuth2 token endpoints, recording
// received calls so test assertions can verify expected behavior.
//
// Graph endpoints served:
//
//	GET  /me/todo/lists/{listId}/tasks          — returns seeded tasks (OData paginated)
//	POST /me/todo/lists/{listId}/tasks          — creates a task; records it
//	PATCH /me/todo/lists/{listId}/tasks/{id}    — updates a task; records it
//	DELETE /me/todo/lists/{listId}/tasks/{id}   — deletes a task; records it
//
// OAuth2 endpoints served:
//
//	POST /{tenant}/oauth2/v2.0/devicecode  — returns a fake device code
//	POST /{tenant}/oauth2/v2.0/token       — returns a fake access token for any device_code or refresh_token
//
// Test-only assertion endpoints:
//
//	GET /__recorded/updates   — all PATCH calls received
//	GET /__recorded/creates   — all POST create calls received
//	GET /__recorded/deletes   — all DELETE calls received
package mstodomock

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/jo-hoe/todomanager/internal/todo/mstodo/dto"
)

// UpdateCall records a single PATCH task call.
type UpdateCall struct {
	ListID  string `json:"listId"`
	TaskID  string `json:"taskId"`
	Content string `json:"content"`
}

// CreateCall records a single POST task call.
type CreateCall struct {
	ListID string   `json:"listId"`
	Task   dto.Task `json:"task"`
}

// DeleteCall records a single DELETE task call.
type DeleteCall struct {
	ListID string `json:"listId"`
	TaskID string `json:"taskId"`
}

// Handler is the mock server HTTP handler. It is safe for concurrent use.
type Handler struct {
	tasks    map[string][]dto.Task // keyed by listId
	log      *slog.Logger
	pageSize int // 0 means no cap
	nextID   int

	mu      sync.Mutex
	updates []UpdateCall
	creates []CreateCall
	deletes []DeleteCall
}

// NewHandler constructs a Handler with the given seed tasks per list.
func NewHandler(tasks map[string][]dto.Task, log *slog.Logger) *Handler {
	if tasks == nil {
		tasks = make(map[string][]dto.Task)
	}
	return &Handler{tasks: tasks, log: log, nextID: 1000}
}

// NewHandlerWithPageSize constructs a Handler that serves at most pageSize tasks per page.
func NewHandlerWithPageSize(tasks map[string][]dto.Task, log *slog.Logger, pageSize int) *Handler {
	h := NewHandler(tasks, log)
	h.pageSize = pageSize
	return h
}

// RecordedUpdates returns a copy of all PATCH calls received.
func (h *Handler) RecordedUpdates() []UpdateCall {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]UpdateCall, len(h.updates))
	copy(out, h.updates)
	return out
}

// RecordedCreates returns a copy of all POST create calls received.
func (h *Handler) RecordedCreates() []CreateCall {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]CreateCall, len(h.creates))
	copy(out, h.creates)
	return out
}

// RecordedDeletes returns a copy of all DELETE calls received.
func (h *Handler) RecordedDeletes() []DeleteCall {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]DeleteCall, len(h.deletes))
	copy(out, h.deletes)
	return out
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.routePost(w, r)
	case http.MethodGet:
		h.routeGet(w, r)
	case http.MethodPatch:
		h.routePatch(w, r)
	case http.MethodDelete:
		h.routeDelete(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) routePost(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case strings.Contains(p, "/oauth2/v2.0/devicecode"):
		h.handleDeviceCode(w, r)
	case strings.Contains(p, "/oauth2/v2.0/token"):
		h.handleToken(w, r)
	case strings.Contains(p, "/tasks") && !strings.Contains(p, "/tasks/"):
		h.handleCreateTask(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) routeGet(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case strings.Contains(p, "/tasks") && !strings.Contains(p, "/tasks/"):
		h.handleListTasks(w, r)
	case p == "/__recorded/updates":
		writeJSON(w, h.RecordedUpdates(), h.log)
	case p == "/__recorded/creates":
		writeJSON(w, h.RecordedCreates(), h.log)
	case p == "/__recorded/deletes":
		writeJSON(w, h.RecordedDeletes(), h.log)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) routePatch(w http.ResponseWriter, r *http.Request) {
	if strings.Contains(r.URL.Path, "/tasks/") {
		h.handleUpdateTask(w, r)
		return
	}
	http.NotFound(w, r)
}

func (h *Handler) routeDelete(w http.ResponseWriter, r *http.Request) {
	if strings.Contains(r.URL.Path, "/tasks/") {
		h.handleDeleteTask(w, r)
		return
	}
	http.NotFound(w, r)
}

// handleDeviceCode returns a fake device-code response.
func (h *Handler) handleDeviceCode(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, dto.DeviceCodeResponse{
		DeviceCode:      "fake-device-code",
		UserCode:        "FAKE-CODE",
		VerificationURI: "https://microsoft.com/devicelogin",
		ExpiresIn:       900,
		Interval:        5,
		Message:         "Go to https://microsoft.com/devicelogin and enter FAKE-CODE",
	}, h.log)
}

// handleToken returns a fake token response for any grant type.
func (h *Handler) handleToken(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, dto.TokenResponse{
		AccessToken:  "fake-access-token",
		RefreshToken: "fake-refresh-token",
		TokenType:    "Bearer",
		ExpiresIn:    3600,
	}, h.log)
}

// handleListTasks serves paginated tasks for a list.
// Path: /me/todo/lists/{listId}/tasks
func (h *Handler) handleListTasks(w http.ResponseWriter, r *http.Request) {
	listID := extractListID(r.URL.Path)
	h.mu.Lock()
	all := append([]dto.Task{}, h.tasks[listID]...)
	h.mu.Unlock()

	limit := h.effectiveLimit(queryInt(r, "$top", 50))
	cursor := r.URL.Query().Get("$skiptoken")

	page, next := paginate(all, cursor, limit)

	resp := dto.TaskList{Value: nullsafe(page)}
	if next != nil {
		// Build an absolute URL so clients following @odata.nextLink get the right host.
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		link := fmt.Sprintf("%s://%s%s?$skiptoken=%s", scheme, r.Host, r.URL.Path, *next)
		resp.ODataNextLink = &link
	}
	writeJSON(w, resp, h.log)
}

// handleCreateTask records a new task and returns a 201 with a generated id.
// Path: /me/todo/lists/{listId}/tasks
func (h *Handler) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	listID := extractListID(r.URL.Path)
	var req dto.CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}

	h.mu.Lock()
	h.nextID++
	newID := fmt.Sprintf("mock-task-%d", h.nextID)
	created := dto.Task{
		ID:          newID,
		Title:       req.Title,
		Body:        req.Body,
		DueDateTime: req.DueDateTime,
		Importance:  req.Importance,
		Status:      req.Status,
	}
	h.tasks[listID] = append(h.tasks[listID], created)
	h.creates = append(h.creates, CreateCall{ListID: listID, Task: created})
	h.mu.Unlock()

	h.log.Info("create recorded", "listID", listID, "taskID", newID, "title", req.Title)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(created); err != nil {
		h.log.Error("writeJSON: encode failed", "err", err)
	}
}

// handleUpdateTask records a PATCH update and returns the updated task.
// Path: /me/todo/lists/{listId}/tasks/{taskId}
func (h *Handler) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	listID, taskID := extractListAndTaskID(r.URL.Path)
	var req dto.UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}

	h.mu.Lock()
	h.updates = append(h.updates, UpdateCall{ListID: listID, TaskID: taskID, Content: req.Title})
	h.mu.Unlock()

	h.log.Info("update recorded", "listID", listID, "taskID", taskID, "title", req.Title)
	writeJSON(w, dto.Task{ID: taskID, Title: req.Title}, h.log)
}

// handleDeleteTask records a DELETE and returns 204.
// Path: /me/todo/lists/{listId}/tasks/{taskId}
func (h *Handler) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	listID, taskID := extractListAndTaskID(r.URL.Path)

	h.mu.Lock()
	h.deletes = append(h.deletes, DeleteCall{ListID: listID, TaskID: taskID})
	h.mu.Unlock()

	h.log.Info("delete recorded", "listID", listID, "taskID", taskID)
	w.WriteHeader(http.StatusNoContent)
}

// DefaultSeed returns a default seed map used in E2E testing.
// The seed contains one task with a due date, one with a plain title (emojifiable),
// and one already-emoji title, all under list "e2e-list".
func DefaultSeed() map[string][]dto.Task {
	return map[string][]dto.Task{
		"e2e-list": {
			{
				ID:          "task-due",
				Title:       "Task with due date",
				DueDateTime: &dto.DateTimeZone{DateTime: "2024-12-01T00:00:00", TimeZone: "UTC"},
			},
			{ID: "task-music", Title: "music practice"},
			{ID: "task-emoji", Title: "🎵 already done"},
		},
	}
}

// --- helpers ---

// extractListID extracts the list id from paths like /me/todo/lists/{listId}/tasks
func extractListID(path string) string {
	// path: .../lists/{listId}/tasks
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if p == "lists" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

// extractListAndTaskID extracts list and task ids from paths like /me/todo/lists/{listId}/tasks/{taskId}
func extractListAndTaskID(path string) (listID, taskID string) {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if p == "lists" && i+1 < len(parts) {
			listID = parts[i+1]
		}
		if p == "tasks" && i+1 < len(parts) {
			taskID = parts[i+1]
		}
	}
	return listID, taskID
}

func paginate(items []dto.Task, cursor string, limit int) ([]dto.Task, *string) {
	start := 0
	if cursor != "" {
		if n, err := strconv.Atoi(cursor); err == nil {
			start = n
		}
	}
	if start >= len(items) {
		return nil, nil
	}
	end := min(start+limit, len(items))
	page := items[start:end]
	var next *string
	if end < len(items) {
		s := strconv.Itoa(end)
		next = &s
	}
	return page, next
}

func nullsafe(s []dto.Task) []dto.Task {
	if s == nil {
		return []dto.Task{}
	}
	return s
}

func (h *Handler) effectiveLimit(requested int) int {
	if h.pageSize > 0 && h.pageSize < requested {
		return h.pageSize
	}
	return requested
}

func queryInt(r *http.Request, key string, defaultVal int) int {
	s := r.URL.Query().Get(key)
	if s == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return defaultVal
	}
	return n
}

func writeJSON(w http.ResponseWriter, v any, log *slog.Logger) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Error("writeJSON: encode failed", "err", err)
	}
}

// Compile-time interface check.
var _ http.Handler = (*Handler)(nil)
