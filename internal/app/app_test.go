package app_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http/httptest"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/app"
	"github.com/jo-hoe/todomanager/internal/config"
	"github.com/jo-hoe/todomanager/internal/feature"
	"github.com/jo-hoe/todomanager/internal/mockserver"
	"github.com/jo-hoe/todomanager/internal/todo"
)

func configWithMover(sourceID, deferredID, locationID string) *config.Config {
	raw := buildRawNode(map[string]any{
		"sourceProjectId": sourceID,
		"rules": []map[string]string{
			{"predicate": "has-due-date", "targetProjectId": deferredID},
			{"predicate": "has-location-reminder", "targetProjectId": locationID},
		},
	})
	return &config.Config{
		Features: []feature.FeatureConfig{
			{Name: "triage", Type: "mover", Config: raw},
		},
	}
}

func buildRawNode(v any) yaml.Node {
	b, _ := yaml.Marshal(v)
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		panic("buildRawNode: yaml.Unmarshal: " + err.Error())
	}
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return *doc.Content[0]
	}
	return doc
}

func TestRunWithClient_MovesExpectedTasks(t *testing.T) {
	tasks := []todo.Task{
		{ID: "1", ProjectID: "src", HasDueDate: true},
		{ID: "2", ProjectID: "src", IsLocationTriggered: true},
		{ID: "3", ProjectID: "src"},
	}
	fake := todo.NewFake(tasks)
	cfg := configWithMover("src", "deferred", "location")

	if err := app.RunWithClient(context.Background(), cfg, fake, slog.Default()); err != nil {
		t.Fatalf("RunWithClient: %v", err)
	}
	if len(fake.Moves) != 2 {
		t.Fatalf("want 2 moves, got %d", len(fake.Moves))
	}

	moveMap := make(map[string]string)
	for _, m := range fake.Moves {
		moveMap[m.TaskID] = m.Target
	}
	if moveMap["1"] != "deferred" {
		t.Errorf("task 1: want deferred, got %s", moveMap["1"])
	}
	if moveMap["2"] != "location" {
		t.Errorf("task 2: want location, got %s", moveMap["2"])
	}
	if _, moved := moveMap["3"]; moved {
		t.Error("task 3: plain task should not be moved")
	}
}

func TestRunWithClient_UnknownFeatureType(t *testing.T) {
	cfg := &config.Config{
		Features: []feature.FeatureConfig{
			{Name: "x", Type: "nonexistent"},
		},
	}
	fake := todo.NewFake(nil)
	if err := app.RunWithClient(context.Background(), cfg, fake, slog.Default()); err == nil {
		t.Error("expected error for unknown feature type")
	}
}

// TestRun_UsesRealTodoistClient tests app.Run (not RunWithClient) end-to-end
// against the in-process mock, covering the client-construction path.
func TestRun_UsesRealTodoistClient(t *testing.T) {
	tasks, reminders := mockserver.DefaultSeed()
	h := mockserver.NewHandler(tasks, reminders, slog.Default())
	srv := httptest.NewServer(h)
	defer srv.Close()

	cfg := &config.Config{
		Todoist: config.TodoistConfig{BaseURL: srv.URL},
		Features: []feature.FeatureConfig{
			{Name: "triage", Type: "mover", Config: buildRawNode(map[string]any{
				"sourceProjectId": "e2e-source",
				"rules": []map[string]string{
					{"predicate": "has-due-date", "targetProjectId": "e2e-deferred"},
					{"predicate": "has-location-reminder", "targetProjectId": "e2e-location"},
				},
			})},
		},
	}
	if err := app.Run(context.Background(), cfg, "dummy-token", slog.Default()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := len(h.RecordedMoves()); got != 2 {
		t.Fatalf("want 2 moves, got %d", got)
	}
}

func TestRunWithClient_FeatureErrorAggregated(t *testing.T) {
	// A feature that fails should not prevent others from running,
	// and the error should be returned from RunWithClient.
	fake := todo.NewFake(nil)
	fake.ListErr = errors.New("list failed")
	cfg := configWithMover("src", "deferred", "location")

	err := app.RunWithClient(context.Background(), cfg, fake, slog.Default())
	if err == nil {
		t.Error("expected error when feature fails")
	}
}

func TestRun_InvalidBaseURL(t *testing.T) {
	cfg := &config.Config{
		Todoist: config.TodoistConfig{BaseURL: "not a url"},
		Features: []feature.FeatureConfig{
			{Name: "x", Type: "mover"},
		},
	}
	if err := app.Run(context.Background(), cfg, "tok", slog.Default()); err == nil {
		t.Error("expected error for invalid base URL")
	}
}
