// Package mstodo implements the todo.Client interface against the Microsoft Graph To Do API.
// Authentication uses the OAuth2 delegated refresh-token flow, which is the only flow supported
// for personal Microsoft accounts. Access tokens are obtained by exchanging the mounted refresh
// token; the returned (rotated) refresh token is discarded since old tokens remain valid for
// up to 90 days. Re-run cmd/mstodo-auth when a run fails with invalid_grant.
package mstodo

// Credentials holds the OAuth2 credentials needed to authenticate against Microsoft Graph.
// These are stored in a JSON file mounted as a Kubernetes Secret and read at startup.
// Never store credentials in YAML config or environment variables.
type Credentials struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret,omitempty"` // empty for public clients
	RefreshToken string `json:"refreshToken"`
	Tenant       string `json:"tenant"` // common | consumers | organizations | <tenant-id>
}
