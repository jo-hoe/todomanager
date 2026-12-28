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
	"github.com/jo-hoe/todomanager/internal/todo/mstodo"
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

	// Load the secret for the active backend from its mounted file.
	var token string
	var creds *mstodo.Credentials
	switch cfg.Backend {
	case config.BackendMSTodo:
		credPath := cfg.MSTodo.CredentialsPath
		if credPath == "" {
			credPath = "/run/secrets/mstodo/credentials" //nolint:gosec // well-known mount path, not a hardcoded credential
		}
		c, loadErr := config.LoadMSTodoCredentials(credPath)
		if loadErr != nil {
			return loadErr
		}
		creds = c
	default: // todoist
		tokenPath := envOrDefault("TOKEN_PATH", "/run/secrets/todoist/token")
		t, loadErr := config.LoadToken(tokenPath)
		if loadErr != nil {
			return loadErr
		}
		token = t
	}

	return app.Run(ctx, cfg, token, creds, log)
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
