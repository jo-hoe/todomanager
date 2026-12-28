// Command todomanager is the Kubernetes CronJob entry point.
// It loads configuration from mounted files, connects to the Todoist API,
// and runs all configured features.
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
	tokenPath := envOrDefault("TOKEN_PATH", "/run/secrets/todoist/token")

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	token, err := config.LoadToken(tokenPath)
	if err != nil {
		return err
	}
	return app.Run(ctx, cfg, token, log)
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
