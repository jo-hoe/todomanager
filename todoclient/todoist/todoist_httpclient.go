package todoist

import "net/http"

type AddHeaderTransport struct {
	T     http.RoundTripper
	token string
}

func (adt *AddHeaderTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Add("Authorization", "Bearer "+adt.token)
	return adt.T.RoundTrip(req)
}

func NewAddHeaderTransport(T http.RoundTripper, token string) *AddHeaderTransport {
	if T == nil {
		T = http.DefaultTransport
	}
	return &AddHeaderTransport{T, token}
}

// creates an http client with injects the REST API token for each request
func NewHttpClient(token string) *http.Client {
	client := http.Client{
		Transport: NewAddHeaderTransport(nil, token),
	}
	return &client
}
