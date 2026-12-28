package mstodo

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

const (
	defaultTokenBaseURL = "https://login.microsoftonline.com" //nolint:gosec // not a credential, it's a public OAuth2 endpoint URL
	tokenTimeout        = 30 * time.Second
)

// tokenEndpoint returns the OAuth2 endpoints for a given tenant, with an optional
// base URL override for testing.
func tokenEndpoint(tenant, tokenBaseURL string) oauth2.Endpoint {
	if tokenBaseURL == "" {
		tokenBaseURL = defaultTokenBaseURL
	}
	return oauth2.Endpoint{
		AuthURL:  fmt.Sprintf("%s/%s/oauth2/v2.0/authorize", tokenBaseURL, tenant),
		TokenURL: fmt.Sprintf("%s/%s/oauth2/v2.0/token", tokenBaseURL, tenant),
	}
}

// newHTTPClient builds an *http.Client whose Transport automatically exchanges and
// refreshes the OAuth2 access token using the provided credentials. The access token
// is obtained via a refresh-token grant on the first request.
//
// The returned refresh token from each exchange is discarded — the mounted credentials
// token remains valid for up to 90 days (MS personal account refresh-token lifetime).
// Re-run cmd/mstodo-auth if the job fails with invalid_grant.
func newHTTPClient(ctx context.Context, cfg Config, creds Credentials) (*http.Client, error) {
	tenant := creds.Tenant
	if tenant == "" {
		tenant = "consumers"
	}

	oauthCfg := &oauth2.Config{
		ClientID:     creds.ClientID,
		ClientSecret: creds.ClientSecret,
		Scopes:       []string{"offline_access", "Tasks.ReadWrite"},
		Endpoint:     tokenEndpoint(tenant, cfg.TokenURL),
	}

	// Set expiry in the past so the library refreshes the token immediately on
	// the first request rather than trying to use a potentially expired access token.
	initial := &oauth2.Token{
		RefreshToken: creds.RefreshToken,
		Expiry:       time.Now().Add(-time.Second),
	}

	src := oauthCfg.TokenSource(ctx, initial)
	inner := oauth2.NewClient(ctx, src)
	inner.Timeout = tokenTimeout
	return inner, nil
}
