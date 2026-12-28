package mstodo_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jo-hoe/todomanager/internal/todo"
	"github.com/jo-hoe/todomanager/internal/todo/mstodo"
	"github.com/jo-hoe/todomanager/internal/todo/mstodo/dto"
)

// tokenStub returns a fake access token for any request.
func tokenStub() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dto.TokenResponse{ //nolint:errcheck // test stub
			AccessToken:  "fake-access-token",
			RefreshToken: "fake-refresh-token",
			TokenType:    "Bearer",
			ExpiresIn:    3600,
		})
	}))
}

// newClient builds a mstodo client pointing at the given graph + token servers.
func newClient(t *testing.T, graphURL, tokenURL string) *mstodo.Client {
	t.Helper()
	c, err := mstodo.New(mstodo.Config{BaseURL: graphURL, TokenURL: tokenURL},
		mstodo.Credentials{ClientID: "test", RefreshToken: "test-refresh", Tenant: "consumers"})
	if err != nil {
		t.Fatalf("mstodo.New: %v", err)
	}
	return c
}

// withListTasks returns a ServeMux that serves the given tasks from /me/todo/lists/{listID}/tasks.
func withListTasks(listID string, tasks []dto.Task) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("/me/todo/lists/%s/tasks", listID), func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dto.TaskList{Value: tasks}) //nolint:errcheck // test stub
	})
	return mux
}

// --- Tests ---

func TestListTasks_SinglePage(t *testing.T) {
	tokenSrv := tokenStub()
	defer tokenSrv.Close()

	tasks := []dto.Task{
		{ID: "1", Title: "music practice", DueDateTime: &dto.DateTimeZone{DateTime: "2024-01-01T00:00:00", TimeZone: "UTC"}},
		{ID: "2", Title: "plain task"},
	}
	graphSrv := httptest.NewServer(withListTasks("list1", tasks))
	defer graphSrv.Close()

	client := newClient(t, graphSrv.URL, tokenSrv.URL)
	got, err := client.ListTasks(context.Background(), "list1")
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 tasks, got %d", len(got))
	}
	if got[0].Content != "music practice" {
		t.Errorf("want Content=music practice, got %q", got[0].Content)
	}
	if !got[0].HasDueDate {
		t.Error("task 1: want HasDueDate=true")
	}
	if got[1].HasDueDate {
		t.Error("task 2: want HasDueDate=false")
	}
	if got[0].IsLocationTriggered || got[1].IsLocationTriggered {
		t.Error("IsLocationTriggered should always be false for mstodo")
	}
	if got[0].ProjectID != "list1" {
		t.Errorf("want ProjectID=list1, got %q", got[0].ProjectID)
	}
}

func TestListTasks_ODataPagination(t *testing.T) {
	tokenSrv := tokenStub()
	defer tokenSrv.Close()

	page1 := []dto.Task{{ID: "1", Title: "a"}}
	page2 := []dto.Task{{ID: "2", Title: "b"}}
	var callCount int

	mux := http.NewServeMux()
	var srvURL string // set after server starts
	mux.HandleFunc("/me/todo/lists/list1/tasks", func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("$skiptoken") == "" {
			next := srvURL + "/me/todo/lists/list1/tasks?$skiptoken=1"
			_ = json.NewEncoder(w).Encode(dto.TaskList{Value: page1, ODataNextLink: &next}) //nolint:errcheck // test stub
		} else {
			_ = json.NewEncoder(w).Encode(dto.TaskList{Value: page2}) //nolint:errcheck // test stub
		}
	})
	graphSrv := httptest.NewServer(mux)
	defer graphSrv.Close()
	srvURL = graphSrv.URL

	client := newClient(t, graphSrv.URL, tokenSrv.URL)
	got, err := client.ListTasks(context.Background(), "list1")
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 tasks across 2 pages, got %d", len(got))
	}
	if callCount != 2 {
		t.Errorf("want 2 page calls, got %d", callCount)
	}
}

func TestUpdateTask_SendsPatchWithTitle(t *testing.T) {
	tokenSrv := tokenStub()
	defer tokenSrv.Close()

	tasks := []dto.Task{{ID: "task1", Title: "old title"}}
	var gotMethod, gotTitle string

	mux := http.NewServeMux()
	mux.HandleFunc("/me/todo/lists/list1/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dto.TaskList{Value: tasks}) //nolint:errcheck // test stub
	})
	mux.HandleFunc("/me/todo/lists/list1/tasks/task1", func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		var req dto.UpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		gotTitle = req.Title
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dto.Task{ID: "task1", Title: req.Title}) //nolint:errcheck // test stub
	})
	graphSrv := httptest.NewServer(mux)
	defer graphSrv.Close()

	client := newClient(t, graphSrv.URL, tokenSrv.URL)
	// Warm the cache.
	if _, err := client.ListTasks(context.Background(), "list1"); err != nil {
		t.Fatalf("ListTasks: %v", err)
	}

	if err := client.UpdateTask(context.Background(), "task1", todo.TaskUpdate{Content: "new title"}); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if gotMethod != http.MethodPatch {
		t.Errorf("want PATCH, got %s", gotMethod)
	}
	if gotTitle != "new title" {
		t.Errorf("want title=new title, got %s", gotTitle)
	}
}

func TestMoveTask_CreateBeforeDelete(t *testing.T) {
	tokenSrv := tokenStub()
	defer tokenSrv.Close()

	tasks := []dto.Task{{ID: "task1", Title: "move me"}}
	var ops []string

	mux := http.NewServeMux()
	// List tasks to warm the cache.
	mux.HandleFunc("/me/todo/lists/src-list/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dto.TaskList{Value: tasks}) //nolint:errcheck // test stub
	})
	// Create in target.
	mux.HandleFunc("/me/todo/lists/target-list/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		ops = append(ops, "create")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(dto.Task{ID: "new-id", Title: "move me"}) //nolint:errcheck // test stub
	})
	// Delete from source.
	mux.HandleFunc("/me/todo/lists/src-list/tasks/task1", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.NotFound(w, r)
			return
		}
		ops = append(ops, "delete")
		w.WriteHeader(http.StatusNoContent)
	})
	graphSrv := httptest.NewServer(mux)
	defer graphSrv.Close()

	client := newClient(t, graphSrv.URL, tokenSrv.URL)
	if _, err := client.ListTasks(context.Background(), "src-list"); err != nil {
		t.Fatalf("ListTasks: %v", err)
	}

	if err := client.MoveTask(context.Background(), "task1", "target-list"); err != nil {
		t.Fatalf("MoveTask: %v", err)
	}
	if len(ops) != 2 || ops[0] != "create" || ops[1] != "delete" {
		t.Errorf("want [create, delete] in order, got %v", ops)
	}
}

func TestMoveTask_CreateFailDoesNotDelete(t *testing.T) {
	tokenSrv := tokenStub()
	defer tokenSrv.Close()

	tasks := []dto.Task{{ID: "task1", Title: "move me"}}
	var deleteCount int

	mux := http.NewServeMux()
	mux.HandleFunc("/me/todo/lists/src-list/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dto.TaskList{Value: tasks}) //nolint:errcheck // test stub
	})
	mux.HandleFunc("/me/todo/lists/target-list/tasks", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	})
	mux.HandleFunc("/me/todo/lists/src-list/tasks/task1", func(w http.ResponseWriter, r *http.Request) {
		deleteCount++
		w.WriteHeader(http.StatusNoContent)
	})
	graphSrv := httptest.NewServer(mux)
	defer graphSrv.Close()

	client := newClient(t, graphSrv.URL, tokenSrv.URL)
	if _, err := client.ListTasks(context.Background(), "src-list"); err != nil {
		t.Fatalf("ListTasks: %v", err)
	}

	if err := client.MoveTask(context.Background(), "task1", "target-list"); err == nil {
		t.Error("expected error when create fails")
	}
	if deleteCount != 0 {
		t.Errorf("delete must not be called when create fails, got %d calls", deleteCount)
	}
}

func TestUpdateTask_NotCached_ReturnsErrTaskNotCached(t *testing.T) {
	tokenSrv := tokenStub()
	defer tokenSrv.Close()
	graphSrv := httptest.NewServer(http.NotFoundHandler())
	defer graphSrv.Close()

	client := newClient(t, graphSrv.URL, tokenSrv.URL)
	err := client.UpdateTask(context.Background(), "unknown-id", todo.TaskUpdate{Content: "x"})
	if err == nil {
		t.Fatal("expected error for uncached task")
	}
	if !errors.Is(err, todo.ErrTaskNotCached) {
		t.Errorf("want ErrTaskNotCached, got: %v", err)
	}
}

func TestListTasks_ServerError(t *testing.T) {
	tokenSrv := tokenStub()
	defer tokenSrv.Close()

	graphSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "error", http.StatusInternalServerError)
	}))
	defer graphSrv.Close()

	client := newClient(t, graphSrv.URL, tokenSrv.URL)
	_, err := client.ListTasks(context.Background(), "list1")
	if err == nil {
		t.Error("expected error on 500 response")
	}
}

func TestListTasks_InvalidGrant_ReturnsError(t *testing.T) {
	// Token server returns invalid_grant to simulate expired refresh token.
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{ //nolint:errcheck // test stub
			"error":             "invalid_grant",
			"error_description": "AADSTS70008: refresh token expired",
		})
	}))
	defer tokenSrv.Close()

	graphSrv := httptest.NewServer(http.NotFoundHandler())
	defer graphSrv.Close()

	client := newClient(t, graphSrv.URL, tokenSrv.URL)
	_, err := client.ListTasks(context.Background(), "list1")
	if err == nil {
		t.Error("expected error when token refresh fails (invalid_grant)")
	}
}
