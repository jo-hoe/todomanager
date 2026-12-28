// Package mockserver provides a Todoist API stub for integration and E2E testing.
// It implements a subset of the Todoist unified API v1, records received move calls,
// and exposes them via a test-only endpoint so assertions can verify expected moves.
//
// Endpoints:
//
//	GET  /api/v1/tasks               — returns seeded tasks (paginated)
//	GET  /api/v1/location_reminders  — returns seeded reminders (paginated)
//	POST /api/v1/tasks/{id}/move     — records (taskID, targetProjectID); returns task
//	GET  /__recorded/moves           — test-only; returns all recorded move calls as JSON
package mockserver

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/jo-hoe/todomanager/internal/todoist/wire"
)

// MoveCall records a single move request received by the mock.
type MoveCall struct {
	TaskID    string `json:"taskId"`
	ProjectID string `json:"projectId"`
}

// UpdateCall records a single update request received by the mock.
type UpdateCall struct {
	TaskID  string `json:"taskId"`
	Content string `json:"content"`
}

// Handler is the mock server HTTP handler. It is safe for concurrent use.
// Use NewHandler or NewHandlerWithPageSize to construct one, then pass it
// to httptest.NewServer in tests or http.ListenAndServe in the deployable binary.
type Handler struct {
	tasks     []wire.Task
	reminders []wire.Reminder
	log       *slog.Logger
	pageSize  int // 0 means use the client-requested limit (up to 200)

	mu      sync.Mutex
	moves   []MoveCall
	updates []UpdateCall
}

// NewHandler constructs a Handler seeded with the given tasks and reminders.
// The page size follows the client-requested limit (max 200).
func NewHandler(tasks []wire.Task, reminders []wire.Reminder, log *slog.Logger) *Handler {
	return &Handler{tasks: tasks, reminders: reminders, log: log}
}

// NewHandlerWithPageSize constructs a Handler that caps each page at pageSize items,
// regardless of the client-requested limit. Use to exercise multi-page fetching in tests.
func NewHandlerWithPageSize(tasks []wire.Task, reminders []wire.Reminder, log *slog.Logger, pageSize int) *Handler {
	return &Handler{tasks: tasks, reminders: reminders, log: log, pageSize: pageSize}
}

// RecordedMoves returns a copy of all move calls received so far.
func (h *Handler) RecordedMoves() []MoveCall {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]MoveCall, len(h.moves))
	copy(out, h.moves)
	return out
}

// RecordedUpdates returns a copy of all update calls received so far.
func (h *Handler) RecordedUpdates() []UpdateCall {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]UpdateCall, len(h.updates))
	copy(out, h.updates)
	return out
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/v1/tasks":
		h.handleListTasks(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/api/v1/location_reminders":
		h.handleListReminders(w, r)
	// Move MUST be checked before the bare update route (longer suffix first).
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/v1/tasks/") && strings.HasSuffix(r.URL.Path, "/move"):
		h.handleMoveTask(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/v1/tasks/"):
		h.handleUpdateTask(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/__recorded/moves":
		h.handleRecordedMoves(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/__recorded/updates":
		h.handleRecordedUpdates(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) handleListTasks(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	limit := h.effectiveLimit(queryInt(r, "limit", 200))
	cursor := r.URL.Query().Get("cursor")

	filtered := h.tasksForProject(projectID)
	page, next := paginate(filtered, cursor, limit)
	writeJSON(w, wire.TaskList{Results: nullsafe(page), NextCursor: next}, h.log)
}

func (h *Handler) handleListReminders(w http.ResponseWriter, r *http.Request) {
	limit := h.effectiveLimit(queryInt(r, "limit", 200))
	cursor := r.URL.Query().Get("cursor")

	page, next := paginate(h.reminders, cursor, limit)
	writeJSON(w, wire.ReminderList{Results: nullsafeR(page), NextCursor: next}, h.log)
}

func (h *Handler) handleMoveTask(w http.ResponseWriter, r *http.Request) {
	// Path: /api/v1/tasks/{id}/move
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/v1/tasks/")
	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) < 2 {
		http.Error(w, "bad path", http.StatusBadRequest)
		return
	}
	taskID := parts[0]

	var req wire.MoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}

	h.mu.Lock()
	h.moves = append(h.moves, MoveCall{TaskID: taskID, ProjectID: req.ProjectID})
	h.mu.Unlock()

	h.log.Info("move recorded", "taskID", taskID, "projectID", req.ProjectID)
	writeJSON(w, wire.Task{ID: taskID, ProjectID: req.ProjectID}, h.log)
}

func (h *Handler) handleRecordedMoves(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, h.RecordedMoves(), h.log)
}

func (h *Handler) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	// Path: /api/v1/tasks/{id}
	taskID := strings.TrimPrefix(r.URL.Path, "/api/v1/tasks/")
	if taskID == "" {
		http.Error(w, "bad path", http.StatusBadRequest)
		return
	}

	var req wire.UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}

	h.mu.Lock()
	h.updates = append(h.updates, UpdateCall{TaskID: taskID, Content: req.Content})
	h.mu.Unlock()

	h.log.Info("update recorded", "taskID", taskID, "content", req.Content)
	writeJSON(w, wire.Task{ID: taskID, Content: req.Content}, h.log)
}

func (h *Handler) handleRecordedUpdates(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, h.RecordedUpdates(), h.log)
}

func (h *Handler) tasksForProject(projectID string) []wire.Task {
	if projectID == "" {
		return h.tasks
	}
	var out []wire.Task
	for _, t := range h.tasks {
		if t.ProjectID == projectID {
			out = append(out, t)
		}
	}
	return out
}

func (h *Handler) effectiveLimit(requested int) int {
	if h.pageSize > 0 && h.pageSize < requested {
		return h.pageSize
	}
	return requested
}

// paginate returns a page of items starting after cursor, up to limit items,
// plus a cursor string pointing to the next page (nil when exhausted).
// cursor is the string-encoded start index; empty means start from zero.
func paginate[T any](items []T, cursor string, limit int) ([]T, *string) {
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

func writeJSON(w http.ResponseWriter, v any, log *slog.Logger) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Error("writeJSON: encode failed", "err", err)
	}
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

// nullsafe returns an empty slice instead of nil so JSON encodes [] not null.
func nullsafe(s []wire.Task) []wire.Task {
	if s == nil {
		return []wire.Task{}
	}
	return s
}

func nullsafeR(s []wire.Reminder) []wire.Reminder {
	if s == nil {
		return []wire.Reminder{}
	}
	return s
}

// DefaultSeed returns the default tasks and reminders used in E2E tests:
// one task with a due date, one with a location reminder, and one plain task,
// all under project "e2e-source".
func DefaultSeed() ([]wire.Task, []wire.Reminder) {
	tasks := []wire.Task{
		{ID: "task-due", ProjectID: "e2e-source", Content: "Task with due date", Due: &wire.Due{Date: "2024-12-01"}},
		{ID: "task-loc", ProjectID: "e2e-source", Content: "Task with location"},
		{ID: "task-plain", ProjectID: "e2e-source", Content: "Plain task"},
	}
	reminders := []wire.Reminder{
		{ID: "rem-1", ItemID: "task-loc", Type: "location", LocLat: 52.52, LocLong: 13.405, LocTrigger: "on_enter"},
	}
	return tasks, reminders
}

// Compile-time interface check.
var _ http.Handler = (*Handler)(nil)
