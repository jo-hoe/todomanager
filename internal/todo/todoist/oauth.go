package todoist

import (
	"context"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

const (
	defaultAuthURL  = "https://app.todoist.com/oauth/authorize"
	defaultTokenURL = "https://api.todoist.com/oauth/access_token" //nolint:gosec // OAuth2 token endpoint URL, not a credential
)

// Credentials holds the OAuth2 credentials for a Todoist application.
// These are written by cmd/todoist-auth and mounted as a Kubernetes Secret.
// Never store credentials in YAML config or environment variables.
type Credentials struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	RefreshToken string `json:"refreshToken"`
}

// OAuthConfig holds the connection settings for the OAuth2 flow.
// TokenURL defaults to the official Todoist token endpoint when empty;
// override for testing to point at an httptest stub.
type OAuthConfig struct {
	TokenURL string
}

// NewOAuthHTTPClient builds an *http.Client whose Transport automatically
// exchanges the refresh token for a fresh access token on each run.
// The returned refresh token from each exchange is ignored — the mounted
// credentials file remains valid until it expires or is revoked.
func NewOAuthHTTPClient(ctx context.Context, cfg OAuthConfig, creds Credentials) *http.Client {
	tokenURL := cfg.TokenURL
	if tokenURL == "" {
		tokenURL = defaultTokenURL
	}

	oauthCfg := &oauth2.Config{
		ClientID:     creds.ClientID,
		ClientSecret: creds.ClientSecret,
		Scopes:       []string{"data:read_write"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  defaultAuthURL,
			TokenURL: tokenURL,
		},
	}

	// Set expiry in the past so the library refreshes on the first request.
	initial := &oauth2.Token{
		RefreshToken: creds.RefreshToken,
		Expiry:       time.Now().Add(-time.Second),
	}

	src := oauthCfg.TokenSource(ctx, initial)
	inner := oauth2.NewClient(ctx, src)
	inner.Timeout = 30 * time.Second
	return inner
}
