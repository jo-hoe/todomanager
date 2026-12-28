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

// Secrets carries the secrets needed to authenticate with the active backend.
// Only the fields relevant to the configured backend need to be set.
type Secrets struct {
	// TodoistToken is the personal API token for Todoist token-auth mode.
	TodoistToken string
	// TodoistOAuth are the OAuth2 credentials for Todoist oauth-auth mode.
	TodoistOAuth *todoist.Credentials
	// MSTodo are the OAuth2 credentials for the Microsoft To Do backend.
	MSTodo *mstodo.Credentials
}

// registry returns the mapping of YAML type names to their factory functions.
// Register new feature types here.
func registry() feature.Registry {
	return feature.Registry{
		"mover": mover.Factory,
		"emoji": emoji.Factory,
	}
}

// Run is the top-level application entry point. It selects the backend based on
// cfg.Backend, builds the client using the provided secrets, and delegates to
// RunWithClient.
func Run(ctx context.Context, cfg *config.Config, secrets Secrets, log *slog.Logger) error {
	var client todo.Client
	backend := cfg.Backend
	if backend == "" {
		backend = config.BackendTodoist
	}
	switch backend {
	case config.BackendTodoist:
		c, err := buildTodoistClient(ctx, cfg, secrets)
		if err != nil {
			return err
		}
		client = c
	case config.BackendMSTodo:
		if secrets.MSTodo == nil {
			return fmt.Errorf("app: mstodo credentials are required when backend=%s", config.BackendMSTodo)
		}
		c, err := mstodo.New(mstodo.Config{
			BaseURL:  cfg.MSTodo.BaseURL,
			TokenURL: cfg.MSTodo.TokenURL,
		}, *secrets.MSTodo)
		if err != nil {
			return fmt.Errorf("app: build mstodo client: %w", err)
		}
		client = c
	default:
		return fmt.Errorf("app: unsupported backend %q", backend)
	}
	return RunWithClient(ctx, cfg, client, log)
}

// buildTodoistClient constructs the Todoist client for the configured auth mode.
func buildTodoistClient(ctx context.Context, cfg *config.Config, secrets Secrets) (*todoist.Client, error) {
	authMode := cfg.Todoist.AuthMode
	if authMode == "" {
		authMode = config.AuthModeToken
	}
	switch authMode {
	case config.AuthModeToken:
		c, err := todoist.New(todoist.Config{BaseURL: cfg.Todoist.BaseURL}, secrets.TodoistToken)
		if err != nil {
			return nil, fmt.Errorf("app: build todoist client (token): %w", err)
		}
		return c, nil
	case config.AuthModeOAuth:
		if secrets.TodoistOAuth == nil {
			return nil, fmt.Errorf("app: todoist oauth credentials are required when authMode=%s", config.AuthModeOAuth)
		}
		hc := todoist.NewOAuthHTTPClient(ctx, todoist.OAuthConfig{TokenURL: cfg.Todoist.TokenURL}, *secrets.TodoistOAuth)
		c, err := todoist.NewWithHTTPClient(todoist.Config{BaseURL: cfg.Todoist.BaseURL}, hc)
		if err != nil {
			return nil, fmt.Errorf("app: build todoist client (oauth): %w", err)
		}
		return c, nil
	default:
		return nil, fmt.Errorf("app: unsupported todoist authMode %q", authMode)
	}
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
