package mstodomock_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jo-hoe/todomanager/internal/mstodomock"
	"github.com/jo-hoe/todomanager/internal/todo/mstodo/dto"
)

func newTestHandler(t *testing.T) (*mstodomock.Handler, *httptest.Server) {
	t.Helper()
	h := mstodomock.NewHandler(mstodomock.DefaultSeed(), slog.Default())
	return h, httptest.NewServer(h)
}

func getJSON(t *testing.T, url string, out any) {
	t.Helper()
	resp, err := http.Get(url) //nolint:gosec,noctx // test helper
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

func TestListTasks_ReturnsSeededTasks(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	var result dto.TaskList
	getJSON(t, srv.URL+"/me/todo/lists/e2e-list/tasks", &result)

	if len(result.Value) != 3 {
		t.Errorf("want 3 seeded tasks, got %d", len(result.Value))
	}
}

func TestCreateTask_RecordsCreate(t *testing.T) {
	h, srv := newTestHandler(t)
	defer srv.Close()

	body := `{"title":"new task"}`
	resp, err := http.Post(srv.URL+"/me/todo/lists/e2e-list/tasks", "application/json", strings.NewReader(body)) //nolint:gosec,noctx // test
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("want 201, got %d", resp.StatusCode)
	}

	creates := h.RecordedCreates()
	if len(creates) != 1 {
		t.Fatalf("want 1 recorded create, got %d", len(creates))
	}
	if creates[0].Task.Title != "new task" {
		t.Errorf("want title=new task, got %s", creates[0].Task.Title)
	}
}

func TestUpdateTask_RecordsUpdate(t *testing.T) {
	h, srv := newTestHandler(t)
	defer srv.Close()

	body := `{"title":"updated title"}`
	req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/me/todo/lists/e2e-list/tasks/task-due", strings.NewReader(body)) //nolint:noctx // test
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PATCH: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	updates := h.RecordedUpdates()
	if len(updates) != 1 {
		t.Fatalf("want 1 recorded update, got %d", len(updates))
	}
	if updates[0].Content != "updated title" {
		t.Errorf("want Content=updated title, got %s", updates[0].Content)
	}
}

func TestDeleteTask_RecordsDelete(t *testing.T) {
	h, srv := newTestHandler(t)
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/me/todo/lists/e2e-list/tasks/task-due", nil) //nolint:noctx // test
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("want 204, got %d", resp.StatusCode)
	}

	deletes := h.RecordedDeletes()
	if len(deletes) != 1 {
		t.Fatalf("want 1 recorded delete, got %d", len(deletes))
	}
	if deletes[0].TaskID != "task-due" {
		t.Errorf("want TaskID=task-due, got %s", deletes[0].TaskID)
	}
}

func TestOAuthToken_ReturnsFakeToken(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/consumers/oauth2/v2.0/token", "application/x-www-form-urlencoded", //nolint:gosec,noctx // test
		strings.NewReader("grant_type=refresh_token&client_id=test&refresh_token=tok"))
	if err != nil {
		t.Fatalf("POST token: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var tok dto.TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		t.Fatalf("decode token response: %v", err)
	}
	if tok.AccessToken == "" {
		t.Error("expected non-empty access token from mock")
	}
}

func TestOAuthDeviceCode_ReturnsFakeCode(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/consumers/oauth2/v2.0/devicecode", "application/x-www-form-urlencoded", //nolint:gosec,noctx // test
		strings.NewReader("client_id=test&scope=offline_access+Tasks.ReadWrite"))
	if err != nil {
		t.Fatalf("POST devicecode: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var dc dto.DeviceCodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&dc); err != nil {
		t.Fatalf("decode devicecode response: %v", err)
	}
	if dc.DeviceCode == "" {
		t.Error("expected non-empty device code from mock")
	}
	if dc.UserCode == "" {
		t.Error("expected non-empty user code from mock")
	}
}

func TestRecordedEndpoints_ReturnJSON(t *testing.T) {
	_, srv := newTestHandler(t)
	defer srv.Close()

	for _, path := range []string{"/__recorded/updates", "/__recorded/creates", "/__recorded/deletes"} {
		var result []any
		getJSON(t, srv.URL+path, &result)
		// Just verify these endpoints return valid JSON arrays (empty initially).
	}
}

func TestListTasks_Pagination(t *testing.T) {
	tasks := []dto.Task{{ID: "1", Title: "a"}, {ID: "2", Title: "b"}, {ID: "3", Title: "c"}}
	h := mstodomock.NewHandlerWithPageSize(map[string][]dto.Task{"list1": tasks}, slog.Default(), 2)
	srv := httptest.NewServer(h)
	defer srv.Close()

	var page1 dto.TaskList
	getJSON(t, srv.URL+"/me/todo/lists/list1/tasks", &page1)
	if len(page1.Value) != 2 {
		t.Fatalf("want 2 items on page 1, got %d", len(page1.Value))
	}
	if page1.ODataNextLink == nil {
		t.Fatal("want nextLink on page 1")
	}

	var page2 dto.TaskList
	getJSON(t, *page1.ODataNextLink, &page2)
	if len(page2.Value) != 1 {
		t.Fatalf("want 1 item on page 2, got %d", len(page2.Value))
	}
	if page2.ODataNextLink != nil {
		t.Error("want no nextLink on last page")
	}
}
