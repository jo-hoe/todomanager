package todoist

import "net/http"

// bearerTransport is an http.RoundTripper that injects a Bearer token into
// every outgoing request. It is the single point where the token is used;
// the token is never embedded in URLs or logged.
type bearerTransport struct {
	token string
	base  http.RoundTripper
}

func (t *bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	// Clone the request so we do not mutate the caller's copy.
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(r) //nolint:wrapcheck // RoundTripper interface contract requires unwrapped transport errors
}
