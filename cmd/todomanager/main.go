// Command todomanager is the Kubernetes CronJob entry point.
// It loads configuration from mounted files, connects to the configured backend
// (Todoist or Microsoft To Do), and runs all configured features.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jo-hoe/todomanager/internal/app"
	"github.com/jo-hoe/todomanager/internal/config"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("todomanager failed", "err", err)
		os.Exit(1)
	}
}

// run is the actual entry point, extracted so deferred calls execute before os.Exit.
func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	configPath := envOrDefault("CONFIG_PATH", "/run/config/config.yaml")

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	secrets, err := loadSecrets(cfg)
	if err != nil {
		return err
	}

	return app.Run(ctx, cfg, secrets, log)
}

// loadSecrets reads the secret file(s) required by the active backend and auth mode.
func loadSecrets(cfg *config.Config) (app.Secrets, error) {
	switch cfg.Backend {
	case config.BackendMSTodo:
		credPath := cfg.MSTodo.CredentialsPath
		if credPath == "" {
			credPath = "/run/secrets/mstodo/credentials" //nolint:gosec // well-known mount path, not a hardcoded credential
		}
		creds, err := config.LoadMSTodoCredentials(credPath)
		if err != nil {
			return app.Secrets{}, err
		}
		return app.Secrets{MSTodo: creds}, nil

	default: // todoist
		switch cfg.Todoist.AuthMode {
		case config.AuthModeOAuth:
			credPath := cfg.Todoist.CredentialsPath
			if credPath == "" {
				credPath = "/run/secrets/todoist-oauth/credentials" //nolint:gosec // well-known mount path
			}
			creds, err := config.LoadTodoistOAuthCredentials(credPath)
			if err != nil {
				return app.Secrets{}, err
			}
			return app.Secrets{TodoistOAuth: creds}, nil

		default: // token
			tokenPath := envOrDefault("TOKEN_PATH", "/run/secrets/todoist/token")
			token, err := config.LoadToken(tokenPath)
			if err != nil {
				return app.Secrets{}, err
			}
			return app.Secrets{TodoistToken: token}, nil
		}
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
