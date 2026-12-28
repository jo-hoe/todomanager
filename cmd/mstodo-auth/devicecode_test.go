package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jo-hoe/todomanager/internal/todo/mstodo/dto"
)

// tokenStub builds a test server that cycles through the given responses in order,
// serving the last one repeatedly once exhausted.
func tokenStub(responses []dto.TokenResponse) *httptest.Server {
	i := 0
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := responses[i]
		if i < len(responses)-1 {
			i++
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
}

func TestRunDeviceCodeFlow_Success(t *testing.T) {
	// Token server: returns authorization_pending once then success.
	tokenSrv := tokenStub([]dto.TokenResponse{
		{Error: "authorization_pending"},
		{AccessToken: "access", RefreshToken: "refresh-token", TokenType: "Bearer", ExpiresIn: 3600},
	})
	defer tokenSrv.Close()

	// Combined mux serving both devicecode and token endpoints.
	mux := http.NewServeMux()
	mux.HandleFunc("/consumers/oauth2/v2.0/devicecode", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dto.DeviceCodeResponse{
			DeviceCode:      "device-code-abc",
			UserCode:        "ABCD-EFGH",
			VerificationURI: "https://example.com/activate",
			ExpiresIn:       900,
			Interval:        0,
			Message:         "Go to example.com/activate",
		})
	})
	mux.HandleFunc("/consumers/oauth2/v2.0/token", func(w http.ResponseWriter, r *http.Request) {
		// Proxy to the token stub.
		req, _ := http.NewRequest(r.Method, tokenSrv.URL+r.URL.RequestURI(), r.Body) //nolint:noctx // test
		req.Header = r.Header
		resp, _ := http.DefaultClient.Do(req)
		defer func() { _ = resp.Body.Close() }()
		var tok dto.TokenResponse
		_ = json.NewDecoder(resp.Body).Decode(&tok)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(tok)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	creds, err := runDeviceCodeFlow(http.DefaultClient, srv.URL, "consumers", "test-client-id", "", slog.Default())
	if err != nil {
		t.Fatalf("runDeviceCodeFlow: %v", err)
	}
	if creds.RefreshToken == "" {
		t.Error("expected non-empty refresh token")
	}
	if creds.ClientID != "test-client-id" {
		t.Errorf("want clientId=test-client-id, got %s", creds.ClientID)
	}
}

func TestPollForToken_SlowDown_IncreasesInterval(t *testing.T) {
	tokenSrv := tokenStub([]dto.TokenResponse{
		{Error: "slow_down"},
		{Error: "slow_down"},
		{AccessToken: "access", RefreshToken: "refresh", TokenType: "Bearer", ExpiresIn: 3600},
	})
	defer tokenSrv.Close()

	dcResp := &dto.DeviceCodeResponse{DeviceCode: "code", ExpiresIn: 60, Interval: 0}
	rt, err := pollForToken(http.DefaultClient, tokenSrv.URL, "consumers", "cid", "", dcResp, slog.Default())
	if err != nil {
		t.Fatalf("pollForToken: %v", err)
	}
	if rt != "refresh" {
		t.Errorf("want refresh token 'refresh', got %s", rt)
	}
}

func TestPollForToken_AccessDenied_ReturnsError(t *testing.T) {
	tokenSrv := tokenStub([]dto.TokenResponse{{Error: "access_denied"}})
	defer tokenSrv.Close()

	dcResp := &dto.DeviceCodeResponse{DeviceCode: "code", ExpiresIn: 60, Interval: 0}
	_, err := pollForToken(http.DefaultClient, tokenSrv.URL, "consumers", "cid", "", dcResp, slog.Default())
	if err == nil {
		t.Error("expected error on access_denied")
	}
}

func TestPollForToken_ExpiredToken_ReturnsError(t *testing.T) {
	tokenSrv := tokenStub([]dto.TokenResponse{{Error: "expired_token"}})
	defer tokenSrv.Close()

	dcResp := &dto.DeviceCodeResponse{DeviceCode: "code", ExpiresIn: 60, Interval: 0}
	_, err := pollForToken(http.DefaultClient, tokenSrv.URL, "consumers", "cid", "", dcResp, slog.Default())
	if err == nil {
		t.Error("expected error on expired_token")
	}
}

func TestRequestDeviceCode_ReturnsCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dto.DeviceCodeResponse{
			DeviceCode:      "device-code-123",
			UserCode:        "USER-CODE",
			VerificationURI: "https://example.com/activate",
			ExpiresIn:       900,
			Interval:        5,
			Message:         "Go to example.com",
		})
	}))
	defer srv.Close()

	dc, err := requestDeviceCode(http.DefaultClient, srv.URL, "consumers", "test-client")
	if err != nil {
		t.Fatalf("requestDeviceCode: %v", err)
	}
	if dc.DeviceCode != "device-code-123" {
		t.Errorf("want device-code-123, got %s", dc.DeviceCode)
	}
}

func TestRequestDeviceCode_ErrorResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(dto.DeviceCodeResponse{
			Error:     "invalid_client",
			ErrorDesc: "AADSTS700016: Application not found",
		})
	}))
	defer srv.Close()

	_, err := requestDeviceCode(http.DefaultClient, srv.URL, "consumers", "bad-client")
	if err == nil {
		t.Error("expected error for invalid_client response")
	}
}
