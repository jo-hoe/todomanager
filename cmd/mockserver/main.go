// Command mockserver is a deployable Todoist API stub for E2E testing.
// The handler logic lives in internal/mockserver so it can be reused
// in-process by integration tests without starting a real HTTP server.
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/jo-hoe/todomanager/internal/mockserver"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	tasks, reminders := mockserver.DefaultSeed()
	handler := mockserver.NewHandler(tasks, reminders, log)
	addr := ":8080"
	log.Info("mock server starting", "addr", addr)
	if err := http.ListenAndServe(addr, handler); err != nil { //nolint:gosec // mock server is test-only, no timeout needed
		log.Error("mock server error", "err", err)
		os.Exit(1)
	}
}
