package emoji_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/feature"
	emojifeature "github.com/jo-hoe/todomanager/internal/feature/emoji"
	"github.com/jo-hoe/todomanager/internal/feature/predicate"
	"github.com/jo-hoe/todomanager/internal/todo"
)

// buildFeature constructs an emoji Feature from inline YAML config.
func buildFeature(t *testing.T, client todo.Client, configYAML string) feature.Feature {
	t.Helper()
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(configYAML), &doc); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	raw := doc
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		raw = *doc.Content[0]
	}
	deps := feature.Deps{
		Client:       client,
		Predicates:   predicate.BuiltIns(),
		Log:          slog.Default(),
		InstanceName: "test-emoji",
	}
	f, err := emojifeature.Factory(deps, raw)
	if err != nil {
		t.Fatalf("emoji.Factory: %v", err)
	}
	return f
}

const defaultCfg = `
sourceProjectId: "proj"
`

func TestEmoji_Name(t *testing.T) {
	f := buildFeature(t, todo.NewFake(nil), defaultCfg)
	if f.Name() != "test-emoji" {
		t.Errorf("want Name=test-emoji, got %s", f.Name())
	}
}

func TestEmoji_TitleWithMatchableWord_IsUpdated(t *testing.T) {
	// "music" is a word goemoji knows; with insertBefore the result differs from input.
	tasks := []todo.Task{{ID: "1", ProjectID: "proj", Content: "music practice"}}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, defaultCfg)

	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.Updates) != 1 {
		t.Fatalf("want 1 update, got %d", len(fake.Updates))
	}
	if fake.Updates[0].TaskID != "1" {
		t.Errorf("want update for task 1, got %s", fake.Updates[0].TaskID)
	}
	if fake.Updates[0].Update.Content == "music practice" {
		t.Error("content should have changed after emojification")
	}
}

func TestEmoji_TitleAlreadyHasEmoji_IsSkipped(t *testing.T) {
	tasks := []todo.Task{{ID: "1", ProjectID: "proj", Content: "🎵 music practice"}}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, defaultCfg)

	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.Updates) != 0 {
		t.Errorf("want 0 updates (already emojified), got %d", len(fake.Updates))
	}
}

func TestEmoji_TitleWithNoMatch_IsSkipped(t *testing.T) {
	// "xyzzy" has no emoji match.
	tasks := []todo.Task{{ID: "1", ProjectID: "proj", Content: "xyzzy task"}}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, defaultCfg)

	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.Updates) != 0 {
		t.Errorf("want 0 updates (no match), got %d", len(fake.Updates))
	}
}

func TestEmoji_InsertAfterStrategy(t *testing.T) {
	tasks := []todo.Task{{ID: "1", ProjectID: "proj", Content: "music practice"}}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, `
sourceProjectId: "proj"
strategy: insertAfter
`)
	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.Updates) != 1 {
		t.Fatalf("want 1 update with insertAfter, got %d", len(fake.Updates))
	}
}

func TestEmoji_ReplaceStrategy(t *testing.T) {
	tasks := []todo.Task{{ID: "1", ProjectID: "proj", Content: "music practice"}}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, `
sourceProjectId: "proj"
strategy: replace
`)
	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.Updates) != 1 {
		t.Fatalf("want 1 update with replace, got %d", len(fake.Updates))
	}
}

func TestEmoji_UpdateError_AggregatedNotFatal(t *testing.T) {
	tasks := []todo.Task{
		{ID: "1", ProjectID: "proj", Content: "music practice"},
		{ID: "2", ProjectID: "proj", Content: "football game"},
	}
	fake := todo.NewFake(tasks)
	fake.UpdateErr = errors.New("update failed")
	f := buildFeature(t, fake, defaultCfg)

	err := f.Run(context.Background())
	if err == nil {
		t.Error("expected aggregated error from update failures")
	}
}

func TestEmoji_ListTasksError(t *testing.T) {
	fake := todo.NewFake(nil)
	fake.ListErr = errors.New("list failed")
	f := buildFeature(t, fake, defaultCfg)

	if err := f.Run(context.Background()); err == nil {
		t.Error("expected error when ListTasks fails")
	}
}

func TestEmoji_ContextCancellation_StopsLoop(t *testing.T) {
	tasks := []todo.Task{
		{ID: "1", ProjectID: "proj", Content: "music practice"},
		{ID: "2", ProjectID: "proj", Content: "football game"},
	}
	fake := todo.NewFake(tasks)
	f := buildFeature(t, fake, defaultCfg)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := f.Run(ctx)
	if err == nil {
		t.Error("expected context cancellation error")
	}
	if len(fake.Updates) != 0 {
		t.Errorf("want 0 updates on cancelled ctx, got %d", len(fake.Updates))
	}
}

// Factory validation tests.

func TestFactory_MissingSourceProjectID(t *testing.T) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(`strategy: insertBefore`), &doc); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	_, err := emojifeature.Factory(feature.Deps{Predicates: predicate.BuiltIns()}, *doc.Content[0])
	if err == nil {
		t.Error("expected error for missing sourceProjectId")
	}
}

func TestFactory_UnknownStrategy(t *testing.T) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte("sourceProjectId: \"p\"\nstrategy: badstrategy"), &doc); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	_, err := emojifeature.Factory(feature.Deps{Predicates: predicate.BuiltIns()}, *doc.Content[0])
	if err == nil {
		t.Error("expected error for unknown strategy")
	}
}

func TestFactory_NegativeMinWordLength(t *testing.T) {
	minLen := -1
	_ = minLen
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte("sourceProjectId: \"p\"\nminWordLength: -1"), &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	_, err := emojifeature.Factory(feature.Deps{Predicates: predicate.BuiltIns()}, *doc.Content[0])
	if err == nil {
		t.Error("expected error for negative minWordLength")
	}
}

func TestFactory_DecodeError(t *testing.T) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(`"just a string"`), &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	_, err := emojifeature.Factory(feature.Deps{Predicates: predicate.BuiltIns()}, *doc.Content[0])
	if err == nil {
		t.Error("expected decode error for non-mapping node")
	}
}

func TestFactory_CustomMinWordLength(t *testing.T) {
	tasks := []todo.Task{{ID: "1", ProjectID: "proj", Content: "go programming"}}
	fake := todo.NewFake(tasks)
	// minWordLength: 2 — matches shorter words
	f := buildFeature(t, fake, `
sourceProjectId: "proj"
minWordLength: 2
`)
	if err := f.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// Not asserting update count — just verifying it runs without error.
}
