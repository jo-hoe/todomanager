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

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	configPath := envOrDefault("CONFIG_PATH", "/run/config/config.yaml")
	tokenPath := envOrDefault("TOKEN_PATH", "/run/secrets/todoist/token")

	cfg, err := config.Load(configPath)
	failOnError(log, "load config", err)

	token, err := config.LoadToken(tokenPath)
	failOnError(log, "load token", err)

	if err := app.Run(ctx, cfg, token, log); err != nil {
		log.Error("todomanager failed", "err", err)
		os.Exit(1)
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func failOnError(log *slog.Logger, op string, err error) {
	if err != nil {
		log.Error("startup failed", "op", op, "err", err)
		os.Exit(1)
	}
}
