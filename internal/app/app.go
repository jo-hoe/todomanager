// Package app is the single wiring point for the application.
// It registers feature types, constructs feature instances from config,
// and runs them. Adding a new feature type requires registering its factory
// here and nothing else.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jo-hoe/todomanager/internal/config"
	"github.com/jo-hoe/todomanager/internal/feature"
	"github.com/jo-hoe/todomanager/internal/feature/emoji"
	"github.com/jo-hoe/todomanager/internal/feature/mover"
	"github.com/jo-hoe/todomanager/internal/feature/predicate"
	"github.com/jo-hoe/todomanager/internal/todo"
	"github.com/jo-hoe/todomanager/internal/todo/todoist"
)

// registry returns the mapping of YAML type names to their factory functions.
// Register new feature types here.
func registry() feature.Registry {
	return feature.Registry{
		"mover": mover.Factory,
		"emoji": emoji.Factory,
	}
}

// Run is the top-level application entry point. It builds the Todoist client,
// constructs all configured feature instances, and runs them, aggregating errors
// so a failure in one feature does not prevent others from running.
func Run(ctx context.Context, cfg *config.Config, token string, log *slog.Logger) error {
	client, err := todoist.New(todoist.Config{BaseURL: cfg.Todoist.BaseURL}, token)
	if err != nil {
		return fmt.Errorf("app: build client: %w", err)
	}
	return RunWithClient(ctx, cfg, client, log)
}

// RunWithClient is like Run but accepts an injected todo.Client.
// This seam allows tests to substitute a fake client without network calls.
func RunWithClient(ctx context.Context, cfg *config.Config, client todo.Client, log *slog.Logger) error {
	base := feature.Deps{
		Client:     client,
		Predicates: predicate.BuiltIns(),
		Log:        log,
	}
	reg := registry()

	features := make([]feature.Feature, 0, len(cfg.Features))
	for _, fc := range cfg.Features {
		f, err := reg.Build(fc, base)
		if err != nil {
			return fmt.Errorf("app: build feature %q: %w", fc.Name, err)
		}
		features = append(features, f)
	}

	var errs []error
	for _, f := range features {
		log.Info("running feature", "name", f.Name())
		if err := f.Run(ctx); err != nil {
			errs = append(errs, fmt.Errorf("feature %q: %w", f.Name(), err))
		}
	}
	return errors.Join(errs...)
}
