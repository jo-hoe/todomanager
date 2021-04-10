package client

import (
	"bytes"
	"io/ioutil"
	"net/http"
	"testing"
)

// RoundTripFunc .
type RoundTripFunc func(req *http.Request) *http.Response

// RoundTrip .
func (f RoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req), nil
}

//NewTestClient returns *http.Client with Transport replaced to avoid making real calls
func NewTestClient(fn RoundTripFunc) *http.Client {
	return &http.Client{
		Transport: RoundTripFunc(fn),
	}
}

func TestMSToDo_GetAllTask(t *testing.T) {
	client := NewTestClient(func(req *http.Request) *http.Response {
		// Test request parameters
		//equals(t, req.URL.String(), "http://example.com/some/path")
		return &http.Response{
			StatusCode: 200,
			// Send response to be tested
			Body: ioutil.NopCloser(bytes.NewBufferString(`{
				"@odata.context": "https://graph.microsoft.com/v1.0/$metadata#users('something.something%40outlook.com')/todo/lists",
				"value": [
					{
						"@odata.etag": "abc",
						"displayName": "Alist",
						"id": "xyz",
						"isOwner": true,
						"isShared": false,
						"wellknownListName": "none"
					},
					{
						"@odata.etag": "def",
						"displayName": "Blist",
						"id": "zyx",
						"isOwner": true,
						"isShared": false,
						"wellknownListName": "none"
					}
				]
			}`)),
			// Must be set to non-nil value or it panics
			Header: make(http.Header),
		}
	})

	api := NewMSToDo(client)

	api.GetAllTask()
}
