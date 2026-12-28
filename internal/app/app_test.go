package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/app"
	"github.com/jo-hoe/todomanager/internal/config"
	"github.com/jo-hoe/todomanager/internal/feature"
	"github.com/jo-hoe/todomanager/internal/mockserver"
	"github.com/jo-hoe/todomanager/internal/mstodomock"
	"github.com/jo-hoe/todomanager/internal/todo"
	mstodocreds "github.com/jo-hoe/todomanager/internal/todo/mstodo"
	todoistcreds "github.com/jo-hoe/todomanager/internal/todo/todoist"
)

// newMSTodoHandler returns an mstodomock handler seeded for E2E-style testing.
func newMSTodoHandler(t *testing.T) http.Handler {
	t.Helper()
	return mstodomock.NewHandler(mstodomock.DefaultSeed(), slog.Default())
}

func configWithMover(sourceID, deferredID, locationID string) *config.Config {
	raw := buildRawNode(map[string]any{
		"sourceProjectId": sourceID,
		"rules": []map[string]string{
			{"predicate": "has-due-date", "targetProjectId": deferredID},
			{"predicate": "has-location-reminder", "targetProjectId": locationID},
		},
	})
	return &config.Config{
		Features: []feature.Config{
			{Name: "triage", Type: "mover", Config: raw},
		},
	}
}

func buildRawNode(v any) yaml.Node {
	b, _ := yaml.Marshal(v)
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		panic("buildRawNode: yaml.Unmarshal: " + err.Error())
	}
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return *doc.Content[0]
	}
	return doc
}

func TestRunWithClient_MovesExpectedTasks(t *testing.T) {
	tasks := []todo.Task{
		{ID: "1", ProjectID: "src", HasDueDate: true},
		{ID: "2", ProjectID: "src", IsLocationTriggered: true},
		{ID: "3", ProjectID: "src"},
	}
	fake := todo.NewFake(tasks)
	cfg := configWithMover("src", "deferred", "location")

	if err := app.RunWithClient(context.Background(), cfg, fake, slog.Default()); err != nil {
		t.Fatalf("RunWithClient: %v", err)
	}
	if len(fake.Moves) != 2 {
		t.Fatalf("want 2 moves, got %d", len(fake.Moves))
	}

	moveMap := make(map[string]string)
	for _, m := range fake.Moves {
		moveMap[m.TaskID] = m.Target
	}
	if moveMap["1"] != "deferred" {
		t.Errorf("task 1: want deferred, got %s", moveMap["1"])
	}
	if moveMap["2"] != "location" {
		t.Errorf("task 2: want location, got %s", moveMap["2"])
	}
	if _, moved := moveMap["3"]; moved {
		t.Error("task 3: plain task should not be moved")
	}
}

func TestRunWithClient_UnknownFeatureType(t *testing.T) {
	cfg := &config.Config{
		Features: []feature.Config{
			{Name: "x", Type: "nonexistent"},
		},
	}
	fake := todo.NewFake(nil)
	if err := app.RunWithClient(context.Background(), cfg, fake, slog.Default()); err == nil {
		t.Error("expected error for unknown feature type")
	}
}

// TestRun_UsesRealTodoistClient tests app.Run (not RunWithClient) end-to-end
// against the in-process mock, covering the client-construction path.
func TestRun_UsesRealTodoistClient(t *testing.T) {
	tasks, reminders := mockserver.DefaultSeed()
	h := mockserver.NewHandler(tasks, reminders, slog.Default())
	srv := httptest.NewServer(h)
	defer srv.Close()

	cfg := &config.Config{
		Todoist: config.TodoistConfig{BaseURL: srv.URL},
		Features: []feature.Config{
			{Name: "triage", Type: "mover", Config: buildRawNode(map[string]any{
				"sourceProjectId": "e2e-source",
				"rules": []map[string]string{
					{"predicate": "has-due-date", "targetProjectId": "e2e-deferred"},
					{"predicate": "has-location-reminder", "targetProjectId": "e2e-location"},
				},
			})},
		},
	}
	if err := app.Run(context.Background(), cfg, app.Secrets{TodoistToken: "dummy-token"}, slog.Default()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := len(h.RecordedMoves()); got != 2 {
		t.Fatalf("want 2 moves, got %d", got)
	}
}

func TestRunWithClient_FeatureErrorAggregated(t *testing.T) {
	// A feature that fails should not prevent others from running,
	// and the error should be returned from RunWithClient.
	fake := todo.NewFake(nil)
	fake.ListErr = errors.New("list failed")
	cfg := configWithMover("src", "deferred", "location")

	err := app.RunWithClient(context.Background(), cfg, fake, slog.Default())
	if err == nil {
		t.Error("expected error when feature fails")
	}
}

func TestRun_InvalidBaseURL(t *testing.T) {
	cfg := &config.Config{
		Todoist: config.TodoistConfig{BaseURL: "not a url"},
		Features: []feature.Config{
			{Name: "x", Type: "mover"},
		},
	}
	if err := app.Run(context.Background(), cfg, app.Secrets{TodoistToken: "tok"}, slog.Default()); err == nil {
		t.Error("expected error for invalid base URL")
	}
}

func TestRun_MSTodoBackend_RunsEmojiFeature(t *testing.T) {
	// Tests app.Run with backend=mstodo pointed at the in-process mstodo mock
	// (which also stubs the OAuth2 token endpoints).
	mockSrv := httptest.NewServer(newMSTodoHandler(t))
	defer mockSrv.Close()

	cfg := &config.Config{
		Backend: config.BackendMSTodo,
		MSTodo: config.MSTodoConfig{
			BaseURL:  mockSrv.URL,
			TokenURL: mockSrv.URL,
			Tenant:   "consumers",
		},
		Features: []feature.Config{
			{Name: "prettify", Type: "emoji", Config: buildRawNode(map[string]any{
				"sourceProjectId": "e2e-list",
			})},
		},
	}
	creds := &mstodocreds.Credentials{
		ClientID:     "test-client",
		RefreshToken: "test-refresh",
		Tenant:       "consumers",
	}

	if err := app.Run(context.Background(), cfg, app.Secrets{MSTodo: creds}, slog.Default()); err != nil {
		t.Fatalf("Run (mstodo backend): %v", err)
	}
}

func TestRun_MSTodoBackend_NilCredentials_ReturnsError(t *testing.T) {
	cfg := &config.Config{
		Backend: config.BackendMSTodo,
		Features: []feature.Config{
			{Name: "x", Type: "emoji"},
		},
	}
	if err := app.Run(context.Background(), cfg, app.Secrets{}, slog.Default()); err == nil {
		t.Error("expected error when mstodo credentials are nil")
	}
}

func TestRun_TodoistOAuthMode_RunsFeature(t *testing.T) {
	// Tests app.Run with authMode=oauth for the Todoist backend.
	// Points both the Graph API and the token endpoint at the in-process Todoist mock +
	// a fake token server.
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "fake-token",
			"refresh_token": "fake-refresh",
			"token_type":    "Bearer",
			"expires_in":    3600,
		})
	}))
	defer tokenSrv.Close()

	tasks, reminders := mockserver.DefaultSeed()
	h := mockserver.NewHandler(tasks, reminders, slog.Default())
	apiSrv := httptest.NewServer(h)
	defer apiSrv.Close()

	cfg := &config.Config{
		Todoist: config.TodoistConfig{
			BaseURL:  apiSrv.URL,
			AuthMode: config.AuthModeOAuth,
			TokenURL: tokenSrv.URL + "/token",
		},
		Features: []feature.Config{
			{Name: "triage", Type: "mover", Config: buildRawNode(map[string]any{
				"sourceProjectId": "e2e-source",
				"rules": []map[string]string{
					{"predicate": "has-due-date", "targetProjectId": "e2e-deferred"},
					{"predicate": "has-location-reminder", "targetProjectId": "e2e-location"},
				},
			})},
		},
	}
	oauthCreds := &todoistcreds.Credentials{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		RefreshToken: "test-refresh",
	}
	secrets := app.Secrets{TodoistOAuth: oauthCreds}

	if err := app.Run(context.Background(), cfg, secrets, slog.Default()); err != nil {
		t.Fatalf("Run (todoist oauth): %v", err)
	}
	if got := len(h.RecordedMoves()); got != 2 {
		t.Fatalf("want 2 moves via oauth client, got %d", got)
	}
}

func TestRun_TodoistOAuthMode_NilCredentials_ReturnsError(t *testing.T) {
	cfg := &config.Config{
		Todoist: config.TodoistConfig{AuthMode: config.AuthModeOAuth},
		Features: []feature.Config{
			{Name: "x", Type: "mover"},
		},
	}
	if err := app.Run(context.Background(), cfg, app.Secrets{}, slog.Default()); err == nil {
		t.Error("expected error when todoist oauth credentials are nil")
	}
}
