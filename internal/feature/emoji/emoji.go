// Package emoji implements the "emoji" feature type, which adds emojis to task titles
// in a configured project using the goemoji library.
package emoji

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jo-hoe/goemoji"

	"github.com/jo-hoe/todomanager/internal/todo"
)

// Config is decoded from the YAML feature config: node for an emoji instance.
type Config struct {
	// SourceProjectID is the project whose task titles will be emojified.
	SourceProjectID string `yaml:"sourceProjectId"`
	// Strategy controls how emojis are inserted into the title.
	// Valid values (k8s-convention camelCase, independent of library internals):
	//   "insertBefore" (default) - prepend emojis before the title
	//   "insertAfter"            - append emojis after the title
	//   "replace"                - replace matched words with emojis
	Strategy string `yaml:"strategy"`
	// MinWordLength is the minimum word length for emoji matching (default 4).
	// A pointer distinguishes "not set" from zero.
	MinWordLength *int `yaml:"minWordLength"`
}

// Feature is the emoji feature instance.
type Feature struct {
	name      string
	client    todo.Client
	source    string
	emojifier *goemoji.Emojifier
	log       *slog.Logger
}

// Name returns the instance name as declared in YAML.
func (f *Feature) Name() string { return f.name }

// Run lists tasks in the source project and emojifies any title that does not
// already contain an emoji. Per-task update errors are aggregated so a single
// failure does not abort the run; the job is designed to be re-run safely.
func (f *Feature) Run(ctx context.Context) error {
	tasks, err := f.client.ListTasks(ctx, f.source)
	if err != nil {
		return fmt.Errorf("list tasks in %s: %w", f.source, err)
	}

	var errs []error
	for _, t := range tasks {
		if err := ctx.Err(); err != nil {
			// Context cancelled (e.g. SIGTERM / activeDeadlineSeconds): stop cleanly.
			errs = append(errs, err)
			break
		}
		if f.emojifier.ContainsEmoji(t.Content) {
			continue // already emojified — skip to stay idempotent
		}
		newContent := f.emojifier.Emojify(t.Content)
		// Only update if the result actually contains emojis — some strategies
		// (e.g. insertBefore) append whitespace even when no emoji matched.
		if !f.emojifier.ContainsEmoji(newContent) {
			continue
		}
		if err := f.client.UpdateTask(ctx, t.ID, todo.TaskUpdate{Content: newContent}); err != nil {
			errs = append(errs, fmt.Errorf("update task %s: %w", t.ID, err))
		}
	}
	return errors.Join(errs...)
}
