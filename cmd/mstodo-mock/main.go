// Command mstodo-mock is a deployable Microsoft Graph To Do API stub for E2E testing.
// The handler logic lives in internal/mstodomock so it can be reused in-process
// by integration tests without starting a real HTTP server.
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/jo-hoe/todomanager/internal/mstodomock"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	handler := mstodomock.NewHandler(mstodomock.DefaultSeed(), log)
	addr := ":8080"
	log.Info("mstodo mock server starting", "addr", addr)
	if err := http.ListenAndServe(addr, handler); err != nil { //nolint:gosec // mock server is test-only, no timeout needed
		log.Error("mstodo mock server error", "err", err)
		os.Exit(1)
	}
}
