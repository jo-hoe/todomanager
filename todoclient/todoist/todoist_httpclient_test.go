package todoist

import (
	"net/http"
	"testing"
)

type mockRoundTripper struct{}

func (mockRoundTripper *mockRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, nil
}

func TestNewHttpClient(t *testing.T) {
	var token = "dummyToken"
	client := NewHttpClient(token)

	if client.Transport == nil {
		t.Error("client.Transport was nil")
	}
}

func TestRoundTrip(t *testing.T) {
	var token = "dummyToken"
	var mockRequest = http.Request{
		Header: http.Header{},
	}
	addHeaderTransport := AddHeaderTransport{&mockRoundTripper{}, token}

	_, err := addHeaderTransport.RoundTrip(&mockRequest)

	if err != nil {
		t.Errorf("Error is not nil but '%v'", err)
	}
	if mockRequest.Header.Get("Authorization") != "Bearer "+token {
		t.Errorf("Expected %v but found %v", "Bearer "+token, mockRequest.Header.Get("Authorization"))
	}
}
