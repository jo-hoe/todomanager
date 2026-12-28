package todoist_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jo-hoe/todomanager/internal/todo/todoist"
	"github.com/jo-hoe/todomanager/internal/todoist/wire"
)

// tokenStub returns a fake access token for any request.
func oauthTokenStub() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "fake-access-token",
			"refresh_token": "fake-refresh-token",
			"token_type":    "Bearer",
			"expires_in":    3600,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
}

func TestNewWithHTTPClient_InvalidBaseURL(t *testing.T) {
	_, err := todoist.NewWithHTTPClient(todoist.Config{BaseURL: "not a url"}, http.DefaultClient)
	if err == nil {
		t.Error("expected error for invalid base URL")
	}
}

func TestNewWithHTTPClient_ValidURL(t *testing.T) {
	c, err := todoist.NewWithHTTPClient(todoist.Config{BaseURL: "https://api.todoist.com"}, http.DefaultClient)
	if err != nil {
		t.Fatalf("NewWithHTTPClient: %v", err)
	}
	if c == nil {
		t.Error("expected non-nil client")
	}
}

func TestNewOAuthHTTPClient_ExchangesToken(t *testing.T) {
	tokenSrv := oauthTokenStub()
	defer tokenSrv.Close()

	creds := todoist.Credentials{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		RefreshToken: "test-refresh",
	}
	hc := todoist.NewOAuthHTTPClient(context.Background(), todoist.OAuthConfig{TokenURL: tokenSrv.URL + "/token"}, creds)
	if hc == nil {
		t.Fatal("expected non-nil http.Client from NewOAuthHTTPClient")
	}
}

func TestOAuthClient_ListTasks_UsesToken(t *testing.T) {
	tokenSrv := oauthTokenStub()
	defer tokenSrv.Close()

	var gotAuth string
	graphMux := http.NewServeMux()
	graphMux.HandleFunc("/api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.TaskList{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	graphMux.HandleFunc("/api/v1/location_reminders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(wire.ReminderList{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	graphSrv := httptest.NewServer(graphMux)
	defer graphSrv.Close()

	creds := todoist.Credentials{
		ClientID:     "cid",
		ClientSecret: "csecret",
		RefreshToken: "rt",
	}
	hc := todoist.NewOAuthHTTPClient(context.Background(), todoist.OAuthConfig{TokenURL: tokenSrv.URL + "/token"}, creds)
	client, err := todoist.NewWithHTTPClient(todoist.Config{BaseURL: graphSrv.URL}, hc)
	if err != nil {
		t.Fatalf("NewWithHTTPClient: %v", err)
	}

	_, err = client.ListTasks(context.Background(), "p1")
	if err != nil {
		t.Fatalf("ListTasks via oauth client: %v", err)
	}
	if gotAuth == "" {
		t.Error("expected Authorization header to be set by oauth transport")
	}
}

func TestOAuthClient_InvalidGrant_ReturnsError(t *testing.T) {
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]string{
			"error":             "invalid_grant",
			"error_description": "refresh token expired",
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	defer tokenSrv.Close()

	graphSrv := httptest.NewServer(http.NotFoundHandler())
	defer graphSrv.Close()

	creds := todoist.Credentials{ClientID: "cid", ClientSecret: "cs", RefreshToken: "expired-rt"}
	hc := todoist.NewOAuthHTTPClient(context.Background(), todoist.OAuthConfig{TokenURL: tokenSrv.URL + "/token"}, creds)
	client, err := todoist.NewWithHTTPClient(todoist.Config{BaseURL: graphSrv.URL}, hc)
	if err != nil {
		t.Fatalf("NewWithHTTPClient: %v", err)
	}

	_, err = client.ListTasks(context.Background(), "p1")
	if err == nil {
		t.Error("expected error when refresh token is invalid (invalid_grant)")
	}
}
