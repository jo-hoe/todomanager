//go:build e2e

// Package e2e contains end-to-end tests that run against a live k3d cluster.
// Run with: go test -tags e2e ./test/e2e/...
// Prerequisites: make start-k3d must have completed successfully and the job must
// have been triggered and completed (make e2e handles this automatically).
package e2e_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/jo-hoe/todomanager/internal/mockserver"
)

// mockServiceURL returns the URL for the mock server's recorded-moves endpoint.
// In CI/E2E this is reached via kubectl port-forward (started by the Makefile).
// Default assumes port-forward on localhost:8081.
func mockServiceURL() string {
	if u := os.Getenv("MOCK_URL"); u != "" {
		return u
	}
	return "http://localhost:8081"
}

func TestE2E_ExpectedMovesRecorded(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/__recorded/moves", mockServiceURL())

	// Poll until all expected moves are recorded or the timeout fires.
	// We expect exactly 2 moves (task-due -> e2e-deferred, task-loc -> e2e-location).
	// task-plain should never appear.
	const wantMoves = 2
	var moves []mockserver.MoveCall
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			t.Fatalf("build request: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			decodeErr := json.NewDecoder(resp.Body).Decode(&moves)
			_ = resp.Body.Close()
			if decodeErr == nil && len(moves) >= wantMoves {
				// All expected moves are recorded — proceed to assertions.
				break
			}
		}

		select {
		case <-ctx.Done():
			t.Fatalf("timed out waiting for %d recorded moves (got %d, last err: %v)", wantMoves, len(moves), err)
		case <-time.After(500 * time.Millisecond):
		}
	}

	assertMoveE2E(t, moves, "task-due", "e2e-deferred")
	assertMoveE2E(t, moves, "task-loc", "e2e-location")
	assertNotMovedE2E(t, moves, "task-plain")
}

func assertMoveE2E(t *testing.T, moves []mockserver.MoveCall, taskID, wantTarget string) {
	t.Helper()
	for _, m := range moves {
		if m.TaskID == taskID {
			if m.ProjectID != wantTarget {
				t.Errorf("task %s: want target %s, got %s", taskID, wantTarget, m.ProjectID)
			}
			return
		}
	}
	t.Errorf("task %s: expected a move call, found none in %+v", taskID, moves)
}

func assertNotMovedE2E(t *testing.T, moves []mockserver.MoveCall, taskID string) {
	t.Helper()
	for _, m := range moves {
		if m.TaskID == taskID {
			t.Errorf("task %s: should not have been moved, but was moved to %s", taskID, m.ProjectID)
		}
	}
}
