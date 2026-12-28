package app_test

import (
	"context"
	"log/slog"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/app"
	"github.com/jo-hoe/todomanager/internal/config"
	"github.com/jo-hoe/todomanager/internal/feature"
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
	err := app.RunWithClient(context.Background(), cfg, fake, slog.Default())
	if err == nil {
		t.Error("expected error for unknown feature type")
	}
}
