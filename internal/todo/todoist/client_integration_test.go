package todoist_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/app"
	"github.com/jo-hoe/todomanager/internal/config"
	"github.com/jo-hoe/todomanager/internal/feature"
	"github.com/jo-hoe/todomanager/internal/mockserver"
	"github.com/jo-hoe/todomanager/internal/todo/todoist"
	"github.com/jo-hoe/todomanager/internal/todoist/wire"
)

// TestIntegration_FullPath exercises the complete pipeline:
// config -> TodoistClient -> pagination -> location-reminder join -> mover -> MoveTask
// against the in-process mock handler. No network, no cluster required.
func TestIntegration_FullPath(t *testing.T) {
	tasks, reminders := mockserver.DefaultSeed()
	handler := mockserver.NewHandler(tasks, reminders, slog.Default())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	cfg := &config.Config{
		Todoist: config.TodoistConfig{BaseURL: srv.URL},
		Features: []feature.FeatureConfig{
			{
				Name: "triage",
				Type: "mover",
				Config: buildYAMLNode(t, map[string]any{
					"sourceProjectId": "e2e-source",
					"rules": []map[string]string{
						{"predicate": "has-due-date", "targetProjectId": "e2e-deferred"},
						{"predicate": "has-location-reminder", "targetProjectId": "e2e-location"},
					},
				}),
			},
		},
	}

	client, err := todoist.New(todoist.Config{BaseURL: srv.URL}, "dummy-token")
	if err != nil {
		t.Fatalf("todoist.New: %v", err)
	}

	if err := app.RunWithClient(context.Background(), cfg, client, slog.Default()); err != nil {
		t.Fatalf("RunWithClient: %v", err)
	}

	moves := handler.RecordedMoves()
	assertMove(t, moves, "task-due", "e2e-deferred")
	assertMove(t, moves, "task-loc", "e2e-location")
	assertNotMoved(t, moves, "task-plain")
}

// TestIntegration_PaginationExercised verifies that the client follows next_cursor
// when the mock returns more tasks than fit on a single page.
func TestIntegration_PaginationExercised(t *testing.T) {
	tasks := make([]wire.Task, 5)
	for i := range tasks {
		tasks[i] = wire.Task{
			ID:        fmt.Sprintf("t%d", i),
			ProjectID: "proj",
			Due:       &wire.Due{Date: "2024-01-01"},
		}
	}
	// pageSize=2 forces 3 pages for 5 tasks
	handler := mockserver.NewHandlerWithPageSize(tasks, nil, slog.Default(), 2)
	srv := httptest.NewServer(handler)
	defer srv.Close()

	cfg := &config.Config{
		Todoist: config.TodoistConfig{BaseURL: srv.URL},
		Features: []feature.FeatureConfig{
			{
				Name: "pagtest",
				Type: "mover",
				Config: buildYAMLNode(t, map[string]any{
					"sourceProjectId": "proj",
					"rules": []map[string]string{
						{"predicate": "has-due-date", "targetProjectId": "dst"},
					},
				}),
			},
		},
	}
	client, err := todoist.New(todoist.Config{BaseURL: srv.URL}, "dummy")
	if err != nil {
		t.Fatalf("todoist.New: %v", err)
	}
	if err := app.RunWithClient(context.Background(), cfg, client, slog.Default()); err != nil {
		t.Fatalf("RunWithClient: %v", err)
	}
	if got := len(handler.RecordedMoves()); got != 5 {
		t.Errorf("want 5 moves (all tasks), got %d", got)
	}
}

// helpers

func assertMove(t *testing.T, moves []mockserver.MoveCall, taskID, wantTarget string) {
	t.Helper()
	for _, m := range moves {
		if m.TaskID == taskID {
			if m.ProjectID != wantTarget {
				t.Errorf("task %s: want target %s, got %s", taskID, wantTarget, m.ProjectID)
			}
			return
		}
	}
	t.Errorf("task %s: expected a move call, found none", taskID)
}

func assertNotMoved(t *testing.T, moves []mockserver.MoveCall, taskID string) {
	t.Helper()
	for _, m := range moves {
		if m.TaskID == taskID {
			t.Errorf("task %s: should not have been moved, but was moved to %s", taskID, m.ProjectID)
			return
		}
	}
}

func buildYAMLNode(t *testing.T, v any) yaml.Node {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return *doc.Content[0]
	}
	return doc
}
