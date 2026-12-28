package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jo-hoe/todomanager/internal/todo/todoist"
)

// oauthFlowConfig holds parameters for the OAuth2 loopback-redirect flow.
type oauthFlowConfig struct {
	ClientID     string
	ClientSecret string
	Port         int
	AuthBaseURL  string // base for /oauth/authorize
	TokenBaseURL string // base for /oauth/access_token
}

// tokenExchangeResponse holds the fields we care about from the token endpoint.
type tokenExchangeResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Error        string `json:"error,omitempty"`
	ErrorDesc    string `json:"error_description,omitempty"`
}

// runOAuthFlow executes the loopback-redirect OAuth2 flow:
//  1. Starts a local HTTP server on 127.0.0.1:<port>/callback
//  2. Prints the authorize URL for the user to open
//  3. Waits for the redirect, verifies state, extracts code
//  4. Exchanges code for tokens, returns credentials
//
// Factored out of main so it can be unit-tested against httptest stubs.
func runOAuthFlow(ctx context.Context, httpClient *http.Client, cfg oauthFlowConfig, log *slog.Logger) (*todoist.Credentials, error) {
	state, err := randomState()
	if err != nil {
		return nil, fmt.Errorf("generate state: %w", err)
	}

	redirectURI := fmt.Sprintf("http://localhost:%d/callback", cfg.Port)
	authURL := buildAuthorizeURL(cfg.AuthBaseURL, cfg.ClientID, state, redirectURI)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", cfg.Port),
		ReadHeaderTimeout: 30 * time.Second,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", buildCallbackHandler(state, codeCh, errCh))
	srv.Handler = mux

	// Start the callback server.
	ln, err := net.Listen("tcp", srv.Addr) //nolint:noctx // CLI server; context controls the OAuth wait, not the listener lifecycle
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", srv.Addr, err)
	}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Shutdown(context.Background()) }() //nolint:contextcheck // best-effort cleanup

	fmt.Printf("\nOpen the following URL in your browser to authorize todomanager:\n\n  %s\n\nWaiting for authorization...\n", authURL)
	log.Info("waiting for OAuth2 callback", "port", cfg.Port)

	select {
	case code := <-codeCh:
		refreshToken, err := exchangeCode(ctx, httpClient, cfg, code, redirectURI)
		if err != nil {
			return nil, err
		}
		return &todoist.Credentials{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RefreshToken: refreshToken,
		}, nil
	case err := <-errCh:
		return nil, err
	case <-ctx.Done():
		return nil, fmt.Errorf("authorization timed out: %w", ctx.Err())
	}
}

// buildCallbackHandler returns an http.HandlerFunc for the /callback endpoint.
// It verifies state, extracts the authorization code, and sends it on codeCh.
func buildCallbackHandler(expectedState string, codeCh chan<- string, errCh chan<- error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if errParam := q.Get("error"); errParam != "" {
			msg := fmt.Errorf("authorization denied: %s: %s", errParam, q.Get("error_description"))
			http.Error(w, msg.Error(), http.StatusBadRequest)
			errCh <- msg
			return
		}
		if q.Get("state") != expectedState {
			msg := fmt.Errorf("state mismatch: possible CSRF attack")
			http.Error(w, msg.Error(), http.StatusBadRequest)
			errCh <- msg
			return
		}
		code := q.Get("code")
		if code == "" {
			msg := fmt.Errorf("no authorization code in callback")
			http.Error(w, msg.Error(), http.StatusBadRequest)
			errCh <- msg
			return
		}
		if _, err := fmt.Fprintln(w, "Authorization successful! You can close this tab."); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		codeCh <- code
	}
}

// exchangeCode exchanges the authorization code for tokens at the token endpoint.
func exchangeCode(ctx context.Context, httpClient *http.Client, cfg oauthFlowConfig, code, redirectURI string) (string, error) {
	tokenURL := cfg.TokenBaseURL + "/oauth/access_token"
	form := url.Values{
		"client_id":     {cfg.ClientID},
		"client_secret": {cfg.ClientSecret},
		"code":          {code},
		"redirect_uri":  {redirectURI},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("POST token endpoint: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var tok tokenExchangeResponse
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return "", fmt.Errorf("decode token response: %w", err)
	}
	if tok.Error != "" {
		return "", fmt.Errorf("token exchange error: %s: %s", tok.Error, tok.ErrorDesc)
	}
	if tok.RefreshToken == "" {
		return "", fmt.Errorf("no refresh_token in response (this may be a legacy app without expiring tokens)")
	}
	return tok.RefreshToken, nil
}

// buildAuthorizeURL constructs the Todoist OAuth2 authorize URL.
func buildAuthorizeURL(authBaseURL, clientID, state, redirectURI string) string {
	params := url.Values{
		"client_id":     {clientID},
		"scope":         {"data:read_write"},
		"state":         {state},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
	}
	return authBaseURL + "/oauth/authorize?" + params.Encode()
}

// randomState generates a cryptographically random state string for CSRF protection.
func randomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("rand.Read: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// writeCredentials JSON-marshals creds and writes them to path with 0600 permissions.
func writeCredentials(path string, creds *todoist.Credentials) error {
	data, err := json.MarshalIndent(creds, "", "  ") //nolint:gosec // marshaling credentials intentionally to write to output file
	if err != nil {
		return fmt.Errorf("marshal credentials: %w", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil { //nolint:gosec // output path from trusted CLI flag
		return fmt.Errorf("write credentials to %s: %w", path, err)
	}
	return nil
}
