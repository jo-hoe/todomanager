package mockserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jo-hoe/todomanager/internal/mockserver"
	"github.com/jo-hoe/todomanager/internal/todoist/wire"
	"log/slog"
)

func newTestHandler(t *testing.T) (*mockserver.Handler, *httptest.Server) {
	t.Helper()
	tasks, reminders := mockserver.DefaultSeed()
	h := mockserver.NewHandler(tasks, reminders, slog.Default())
	return h, httptest.NewServer(h)
}

func getJSON(t *testing.T, url string, out any) {
	t.Helper()
	resp, err := http.Get(url) //nolint:gosec,noctx // test helper; variable URL is intentional
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d", url, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatalf("decode: %v", err)
	}
}

func TestListTasks_InvalidLimitUsesDefault(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	// limit=0 and limit=-1 should fall back to the default (all results).
	for _, q := range []string{"limit=0", "limit=-5", "limit=notanumber"} {
		var result wire.TaskList
		getJSON(t, srv.URL+"/api/v1/tasks?project_id=e2e-source&"+q, &result)
		if len(result.Results) == 0 {
			t.Errorf("query %q: expected results with default limit, got 0", q)
		}
	}
}

func TestListTasks_NoProjectFilter_ReturnsAll(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	// No project_id filter — should return all seeded tasks.
	var result wire.TaskList
	getJSON(t, srv.URL+"/api/v1/tasks", &result)
	if len(result.Results) != 3 {
		t.Errorf("want all 3 tasks without project filter, got %d", len(result.Results))
	}
}

func TestListTasks_ReturnsTasksForProject(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	var result wire.TaskList
	getJSON(t, srv.URL+"/api/v1/tasks?project_id=e2e-source", &result)

	if len(result.Results) != 3 {
		t.Errorf("want 3 tasks, got %d", len(result.Results))
	}
	if result.NextCursor != nil {
		t.Errorf("want no next cursor on single page, got %v", *result.NextCursor)
	}
}

func TestListTasks_UnknownProjectReturnsEmpty(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	var result wire.TaskList
	getJSON(t, srv.URL+"/api/v1/tasks?project_id=does-not-exist", &result)

	if len(result.Results) != 0 {
		t.Errorf("want 0 tasks for unknown project, got %d", len(result.Results))
	}
}

func TestListTasks_Pagination(t *testing.T) {
	tasks, _ := mockserver.DefaultSeed()
	h := mockserver.NewHandlerWithPageSize(tasks, nil, slog.Default(), 2)
	srv := httptest.NewServer(h)
	defer srv.Close()

	var page1 wire.TaskList
	getJSON(t, srv.URL+"/api/v1/tasks?project_id=e2e-source&limit=2", &page1)
	if len(page1.Results) != 2 {
		t.Fatalf("want 2 results on page 1, got %d", len(page1.Results))
	}
	if page1.NextCursor == nil {
		t.Fatal("want a next cursor after page 1")
	}

	var page2 wire.TaskList
	getJSON(t, srv.URL+"/api/v1/tasks?project_id=e2e-source&cursor="+*page1.NextCursor, &page2)
	if len(page2.Results) != 1 {
		t.Fatalf("want 1 result on page 2, got %d", len(page2.Results))
	}
	if page2.NextCursor != nil {
		t.Error("want no cursor after last page")
	}
}

func TestListReminders_ReturnsLocationReminder(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	var result wire.ReminderList
	getJSON(t, srv.URL+"/api/v1/location_reminders", &result)

	if len(result.Results) != 1 {
		t.Fatalf("want 1 reminder, got %d", len(result.Results))
	}
	if result.Results[0].ItemID != "task-loc" {
		t.Errorf("want ItemID=task-loc, got %s", result.Results[0].ItemID)
	}
}

func TestMoveTask_RecordsMove(t *testing.T) {
	h, srv := newTestHandler(t)
	defer srv.Close()

	body := `{"project_id":"target-proj"}`
	resp, err := http.Post(srv.URL+"/api/v1/tasks/task-due/move", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}

	moves := h.RecordedMoves()
	if len(moves) != 1 {
		t.Fatalf("want 1 recorded move, got %d", len(moves))
	}
	if moves[0].TaskID != "task-due" || moves[0].ProjectID != "target-proj" {
		t.Errorf("unexpected move: %+v", moves[0])
	}
}

func TestRecordedMoves_ReturnsAll(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	for _, id := range []string{"t1", "t2", "t3"} {
		body := `{"project_id":"dst"}`
		resp, err := http.Post(srv.URL+"/api/v1/tasks/"+id+"/move", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("POST: %v", err)
		}
		_ = resp.Body.Close()
	}

	var moves []mockserver.MoveCall
	getJSON(t, srv.URL+"/__recorded/moves", &moves)
	if len(moves) != 3 {
		t.Errorf("want 3 recorded moves, got %d", len(moves))
	}
}

func TestMoveTask_BadPath(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/v1/tasks/move", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("want 400 for bad path, got %d", resp.StatusCode)
	}
}

func TestMoveTask_BadBody(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/v1/tasks/t1/move", "application/json", strings.NewReader("not-json"))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("want 400 for bad body, got %d", resp.StatusCode)
	}
}

func TestUnknownRoute_Returns404(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/unknown")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("want 404, got %d", resp.StatusCode)
	}
}

func TestNewHandlerWithPageSize_LimitsPage(t *testing.T) {
	tasks, reminders := mockserver.DefaultSeed()
	h := mockserver.NewHandlerWithPageSize(tasks, reminders, slog.Default(), 1)
	srv := httptest.NewServer(h)
	defer srv.Close()

	var result wire.TaskList
	getJSON(t, srv.URL+"/api/v1/tasks?project_id=e2e-source&limit=200", &result)
	if len(result.Results) != 1 {
		t.Errorf("want page capped at 1, got %d", len(result.Results))
	}
	if result.NextCursor == nil {
		t.Error("want next cursor when page is capped")
	}
}

func TestUpdateTask_RecordsUpdate(t *testing.T) {
	h, srv := newTestHandler(t)
	defer srv.Close()

	body := `{"content":"new title"}`
	resp, err := http.Post(srv.URL+"/api/v1/tasks/task-due", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}

	updates := h.RecordedUpdates()
	if len(updates) != 1 {
		t.Fatalf("want 1 recorded update, got %d", len(updates))
	}
	if updates[0].TaskID != "task-due" {
		t.Errorf("want TaskID=task-due, got %s", updates[0].TaskID)
	}
	if updates[0].Content != "new title" {
		t.Errorf("want Content=new title, got %s", updates[0].Content)
	}
}

func TestUpdateTask_DoesNotCollideWithMoveRoute(t *testing.T) {
	h, srv := newTestHandler(t)
	defer srv.Close()

	// move a task
	moveBody := `{"project_id":"target"}`
	resp, err := http.Post(srv.URL+"/api/v1/tasks/task-due/move", "application/json", strings.NewReader(moveBody))
	if err != nil {
		t.Fatalf("POST move: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// update a different task
	updateBody := `{"content":"new title"}`
	resp2, err := http.Post(srv.URL+"/api/v1/tasks/task-loc", "application/json", strings.NewReader(updateBody))
	if err != nil {
		t.Fatalf("POST update: %v", err)
	}
	defer func() { _ = resp2.Body.Close() }()

	if len(h.RecordedMoves()) != 1 {
		t.Errorf("want 1 move, got %d", len(h.RecordedMoves()))
	}
	if len(h.RecordedUpdates()) != 1 {
		t.Errorf("want 1 update, got %d", len(h.RecordedUpdates()))
	}
}

func TestRecordedUpdates_ReturnsAll(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	for _, id := range []string{"task-due", "task-loc"} {
		body := `{"content":"new title"}`
		resp, err := http.Post(srv.URL+"/api/v1/tasks/"+id, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("POST: %v", err)
		}
		_ = resp.Body.Close()
	}

	var updates []mockserver.UpdateCall
	getJSON(t, srv.URL+"/__recorded/updates", &updates)
	if len(updates) != 2 {
		t.Errorf("want 2 recorded updates, got %d", len(updates))
	}
}
