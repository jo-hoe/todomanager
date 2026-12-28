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
	"github.com/jo-hoe/todomanager/internal/todo/mstodo"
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

// Run is the top-level application entry point. It selects the backend based on
// cfg.Backend, builds the client using the provided secret, and delegates to RunWithClient.
// token is the Todoist bearer token (used when backend=todoist).
// creds is the mstodo OAuth credentials (used when backend=mstodo).
// Exactly one of token or creds should be non-empty; the unused one is ignored.
func Run(ctx context.Context, cfg *config.Config, token string, creds *mstodo.Credentials, log *slog.Logger) error {
	backend := cfg.Backend
	if backend == "" {
		backend = config.BackendTodoist
	}
	var client todo.Client
	switch backend {
	case config.BackendTodoist:
		c, err := todoist.New(todoist.Config{BaseURL: cfg.Todoist.BaseURL}, token)
		if err != nil {
			return fmt.Errorf("app: build todoist client: %w", err)
		}
		client = c
	case config.BackendMSTodo:
		if creds == nil {
			return fmt.Errorf("app: mstodo credentials are required when backend=%s", config.BackendMSTodo)
		}
		c, err := mstodo.New(mstodo.Config{
			BaseURL:  cfg.MSTodo.BaseURL,
			TokenURL: cfg.MSTodo.TokenURL,
		}, *creds)
		if err != nil {
			return fmt.Errorf("app: build mstodo client: %w", err)
		}
		client = c
	default:
		return fmt.Errorf("app: unsupported backend %q", backend)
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
