package mover_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/feature"
	"github.com/jo-hoe/todomanager/internal/feature/mover"
	"github.com/jo-hoe/todomanager/internal/feature/predicate"
	"github.com/jo-hoe/todomanager/internal/todo"
)

// buildFeature is a test helper that constructs a mover Feature from inline YAML config.
func buildFeature(t *testing.T, client todo.Client, configYAML string) feature.Feature {
	t.Helper()
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(configYAML), &node); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	// yaml.Unmarshal wraps in a document node; unwrap to the mapping node.
	raw := node
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		raw = *node.Content[0]
	}
	deps := feature.Deps{
		Client:       client,
		Predicates:   predicate.BuiltIns(),
		Log:          slog.Default(),
		InstanceName: "test-instance",
	}
	f, err := mover.Factory(deps, raw)
	if err != nil {
		t.Fatalf("mover.Factory: %v", err)
	}
	return f
}

const defaultConfig = `
sourceProjectId: "src"
rules:
  - predicate: has-due-date
    targetProjectId: "deferred"
  - predicate: has-location-reminder
    targetProjectId: "location"
`

func TestMover_DueDateWinsByDefault(t *testing.T) {
	tasks := []todo.Task{
		{ID: "1", ProjectID: "src", HasDueDate: true, IsLocationTriggered: true},
	}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, defaultConfig)

	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.Moves) != 1 {
		t.Fatalf("want 1 move, got %d", len(fake.Moves))
	}
	if fake.Moves[0].Target != "deferred" {
		t.Errorf("want move to deferred (due-date wins), got %s", fake.Moves[0].Target)
	}
}

func TestMover_LocationWinsWhenRuleOrderReversed(t *testing.T) {
	const reversedConfig = `
sourceProjectId: "src"
rules:
  - predicate: has-location-reminder
    targetProjectId: "location"
  - predicate: has-due-date
    targetProjectId: "deferred"
`
	tasks := []todo.Task{
		{ID: "1", ProjectID: "src", HasDueDate: true, IsLocationTriggered: true},
	}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, reversedConfig)

	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.Moves) != 1 {
		t.Fatalf("want 1 move, got %d", len(fake.Moves))
	}
	if fake.Moves[0].Target != "location" {
		t.Errorf("want move to location (location rule first), got %s", fake.Moves[0].Target)
	}
}

func TestMover_PlainTaskNotMoved(t *testing.T) {
	tasks := []todo.Task{
		{ID: "1", ProjectID: "src", HasDueDate: false, IsLocationTriggered: false},
	}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, defaultConfig)

	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.Moves) != 0 {
		t.Errorf("want 0 moves for plain task, got %d", len(fake.Moves))
	}
}

func TestMover_TaskAlreadyInTargetNotMoved(t *testing.T) {
	tasks := []todo.Task{
		// Task already lives in the deferred project.
		{ID: "1", ProjectID: "deferred", HasDueDate: true},
	}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, defaultConfig)

	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.Moves) != 0 {
		t.Errorf("want 0 moves (already placed), got %d", len(fake.Moves))
	}
}

func TestMover_MoveErrorAggregatedNotFatal(t *testing.T) {
	tasks := []todo.Task{
		{ID: "1", ProjectID: "src", HasDueDate: true},
		{ID: "2", ProjectID: "src", HasDueDate: true},
	}
	fake := todo.NewFake(tasks)
	fake.MoveErr = errors.New("transient error")
	f := buildFeature(t, fake, defaultConfig)

	err := f.Run(context.Background())
	if err == nil {
		t.Fatal("expected aggregated error from move failures")
	}
	// Both tasks should have been attempted despite the first failing.
	// (MoveErr fails all moves; we just verify Run returns an error.)
}

func TestMover_ContextCancellationStopsLoop(t *testing.T) {
	tasks := []todo.Task{
		{ID: "1", ProjectID: "src", HasDueDate: true},
		{ID: "2", ProjectID: "src", HasDueDate: true},
	}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, defaultConfig)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	err := f.Run(ctx)
	if err == nil {
		t.Error("expected context cancellation error")
	}
	// No moves should have been attempted on a pre-cancelled context.
	if len(fake.Moves) != 0 {
		t.Errorf("want 0 moves on cancelled ctx, got %d", len(fake.Moves))
	}
}

func TestFactory_MissingTargetProjectID(t *testing.T) {
	const cfg = `
sourceProjectId: "s"
rules:
  - predicate: has-due-date
    targetProjectId: ""
`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(cfg), &node); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	_, err := mover.Factory(feature.Deps{Predicates: predicate.BuiltIns()}, *node.Content[0])
	if err == nil {
		t.Error("expected error for empty targetProjectId")
	}
}

func TestFeature_Name(t *testing.T) {
	f := buildFeature(t, todo.NewFake(nil), defaultConfig)
	if f.Name() != "test-instance" {
		t.Errorf("want Name=test-instance, got %s", f.Name())
	}
}

func TestFactory_MissingSourceProjectID(t *testing.T) {
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(`rules: [{predicate: has-due-date, targetProjectId: x}]`), &node); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	raw := *node.Content[0]
	_, err := mover.Factory(feature.Deps{Predicates: predicate.BuiltIns()}, raw)
	if err == nil {
		t.Error("expected error for missing sourceProjectId")
	}
}

func TestFactory_UnknownPredicate(t *testing.T) {
	const cfg = `
sourceProjectId: "s"
rules:
  - predicate: unknown-predicate
    targetProjectId: x
`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(cfg), &node); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	raw := *node.Content[0]
	_, err := mover.Factory(feature.Deps{Predicates: predicate.BuiltIns()}, raw)
	if err == nil {
		t.Error("expected error for unknown predicate")
	}
}

func TestFactory_DecodeError(t *testing.T) {
	// A scalar node (not a mapping) causes Decode to fail.
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(`"just a string"`), &node); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	_, err := mover.Factory(feature.Deps{Predicates: predicate.BuiltIns()}, *node.Content[0])
	if err == nil {
		t.Error("expected decode error for non-mapping node")
	}
}

func TestMover_ListTasksError(t *testing.T) {
	fake := todo.NewFake(nil)
	fake.ListErr = errors.New("list failed")
	f := buildFeature(t, fake, defaultConfig)
	if err := f.Run(context.Background()); err == nil {
		t.Error("expected error when ListTasks fails")
	}
}
