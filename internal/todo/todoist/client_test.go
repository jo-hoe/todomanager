package todoist_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jo-hoe/todomanager/internal/todo"
	"github.com/jo-hoe/todomanager/internal/todo/todoist"
	"github.com/jo-hoe/todomanager/internal/todoist/wire"
)

// newTestClient points a real Client at the given test server URL.
func newTestClient(t *testing.T, serverURL string) *todoist.Client {
	t.Helper()
	c, err := todoist.New(todoist.Config{BaseURL: serverURL}, "test-token")
	if err != nil {
		t.Fatalf("todoist.New: %v", err)
	}
	return c
}

// newMockServer creates a simple httptest server with static task and reminder pages.
func newMockServer(t *testing.T, tasks []wire.Task, reminders []wire.Reminder) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.TaskList{Results: tasks}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	mux.HandleFunc("/api/v1/location_reminders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.ReminderList{Results: reminders}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	return httptest.NewServer(mux)
}

func TestListTasks_SinglePage(t *testing.T) {
	tasks := []wire.Task{
		{ID: "1", ProjectID: "p1", Content: "task with due", Due: &wire.Due{Date: "2024-01-01"}},
		{ID: "2", ProjectID: "p1", Content: "plain task"},
	}
	reminders := []wire.Reminder{
		{ID: "r1", ItemID: "2", Type: "location"},
	}
	srv := newMockServer(t, tasks, reminders)
	defer srv.Close()

	got, err := newTestClient(t, srv.URL).ListTasks(context.Background(), "p1")
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 tasks, got %d", len(got))
	}
	if !got[0].HasDueDate {
		t.Error("task 1: want HasDueDate=true")
	}
	if got[0].IsLocationTriggered {
		t.Error("task 1: want IsLocationTriggered=false")
	}
	if got[1].HasDueDate {
		t.Error("task 2: want HasDueDate=false")
	}
	if !got[1].IsLocationTriggered {
		t.Error("task 2: want IsLocationTriggered=true")
	}
}

func TestListTasks_Pagination(t *testing.T) {
	page1 := []wire.Task{{ID: "1", ProjectID: "p1", Content: "a"}}
	page2 := []wire.Task{{ID: "2", ProjectID: "p1", Content: "b"}}
	var taskCallCount int
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		taskCallCount++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("cursor") == "" {
			next := "next-page"
			if err := json.NewEncoder(w).Encode(wire.TaskList{Results: page1, NextCursor: &next}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		} else {
			if err := json.NewEncoder(w).Encode(wire.TaskList{Results: page2}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}
	})
	mux.HandleFunc("/api/v1/location_reminders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.ReminderList{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	got, err := newTestClient(t, srv.URL).ListTasks(context.Background(), "p1")
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 tasks across pages, got %d", len(got))
	}
	if taskCallCount != 2 {
		t.Errorf("want 2 task-page calls, got %d", taskCallCount)
	}
}

func TestMoveTask(t *testing.T) {
	var gotPath string
	var gotBody wire.MoveRequest
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks/", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.Task{ID: "task1", ProjectID: "target-proj"}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	err := newTestClient(t, srv.URL).MoveTask(context.Background(), "task1", "target-proj")
	if err != nil {
		t.Fatalf("MoveTask: %v", err)
	}
	if gotPath != "/api/v1/tasks/task1/move" {
		t.Errorf("want path /api/v1/tasks/task1/move, got %s", gotPath)
	}
	if gotBody.ProjectID != "target-proj" {
		t.Errorf("want ProjectID=target-proj, got %s", gotBody.ProjectID)
	}
}

func TestBearerTokenHeader(t *testing.T) {
	var gotAuth string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.TaskList{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	mux.HandleFunc("/api/v1/location_reminders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.ReminderList{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, err := todoist.New(todoist.Config{BaseURL: srv.URL}, "my-secret-token")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, _ = c.ListTasks(context.Background(), "p1")
	if gotAuth != "Bearer my-secret-token" {
		t.Errorf("want 'Bearer my-secret-token', got %q", gotAuth)
	}
}

func TestNew_EmptyBaseURL_UsesDefault(t *testing.T) {
	// Exercises the base == "" -> defaultBaseURL branch in New.
	c, err := todoist.New(todoist.Config{}, "tok")
	if err != nil {
		t.Fatalf("New with empty BaseURL: %v", err)
	}
	if c == nil {
		t.Error("expected non-nil client")
	}
}

func TestListTasks_ReminderPagination(t *testing.T) {
	// Exercises the multi-page path in fetchLocationReminderIDs.
	tasks := []wire.Task{{ID: "t1", ProjectID: "p1"}}
	remPage1 := []wire.Reminder{{ID: "r1", ItemID: "t1", Type: "location"}}
	remPage2 := []wire.Reminder{{ID: "r2", ItemID: "t2", Type: "location"}}
	var reminderCallCount int
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.TaskList{Results: tasks}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	mux.HandleFunc("/api/v1/location_reminders", func(w http.ResponseWriter, r *http.Request) {
		reminderCallCount++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("cursor") == "" {
			next := "page2"
			if err := json.NewEncoder(w).Encode(wire.ReminderList{Results: remPage1, NextCursor: &next}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		} else {
			if err := json.NewEncoder(w).Encode(wire.ReminderList{Results: remPage2}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	got, err := newTestClient(t, srv.URL).ListTasks(context.Background(), "p1")
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if reminderCallCount != 2 {
		t.Errorf("want 2 reminder page calls, got %d", reminderCallCount)
	}
	if !got[0].IsLocationTriggered {
		t.Error("task t1 should be location triggered")
	}
}

func TestNew_InvalidBaseURL(t *testing.T) {
	_, err := todoist.New(todoist.Config{BaseURL: "not a url"}, "tok")
	if err == nil {
		t.Error("expected error for invalid base URL")
	}
}

func TestListTasks_ServerError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	})
	mux.HandleFunc("/api/v1/location_reminders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.ReminderList{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	_, err := newTestClient(t, srv.URL).ListTasks(context.Background(), "p1")
	if err == nil {
		t.Error("expected error on 500 response")
	}
}

func TestListTasks_ReminderServerError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.TaskList{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	mux.HandleFunc("/api/v1/location_reminders", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	_, err := newTestClient(t, srv.URL).ListTasks(context.Background(), "p1")
	if err == nil {
		t.Error("expected error on 500 from location reminders")
	}
}

func TestListTasks_InvalidResponseBody(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte("not valid json")); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	mux.HandleFunc("/api/v1/location_reminders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.ReminderList{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	_, err := newTestClient(t, srv.URL).ListTasks(context.Background(), "p1")
	if err == nil {
		t.Error("expected error on invalid JSON response body")
	}
}

func TestMoveTask_ServerError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	err := newTestClient(t, srv.URL).MoveTask(context.Background(), "task1", "proj2")
	if err == nil {
		t.Error("expected error on 500 response from move")
	}
}

func TestListTasks_ContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Never responds — context should cancel first.
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := newTestClient(t, srv.URL).ListTasks(ctx, "p1")
	if err == nil {
		t.Error("expected error on cancelled context")
	}
}

func TestUpdateTask_SendsCorrectBodyAndPath(t *testing.T) {
	var gotPath string
	var gotBody wire.UpdateRequest
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks/", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.Task{ID: "task1", Content: gotBody.Content}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	err := newTestClient(t, srv.URL).UpdateTask(context.Background(), "task1", todo.TaskUpdate{Content: "new title"})
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if gotPath != "/api/v1/tasks/task1" {
		t.Errorf("want path /api/v1/tasks/task1, got %s", gotPath)
	}
	if gotBody.Content != "new title" {
		t.Errorf("want Content=new title, got %s", gotBody.Content)
	}
}

func TestUpdateTask_ServerError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/tasks/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	err := newTestClient(t, srv.URL).UpdateTask(context.Background(), "task1", todo.TaskUpdate{Content: "x"})
	if err == nil {
		t.Error("expected error on 500 response from update")
	}
}
