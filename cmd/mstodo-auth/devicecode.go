package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jo-hoe/todomanager/internal/todo/mstodo"
	"github.com/jo-hoe/todomanager/internal/todo/mstodo/dto"
)

const deviceCodeScope = "offline_access Tasks.ReadWrite"

// runDeviceCodeFlow performs the OAuth2 device-code flow and returns credentials
// containing the refresh token. It is factored out of main so it can be unit-tested
// against an httptest stub.
func runDeviceCodeFlow(client *http.Client, tokenBaseURL, tenant, clientID, clientSecret string, log *slog.Logger) (*mstodo.Credentials, error) {
	dcResp, err := requestDeviceCode(client, tokenBaseURL, tenant, clientID)
	if err != nil {
		return nil, fmt.Errorf("request device code: %w", err)
	}

	fmt.Printf("\n%s\n\n", dcResp.Message)
	fmt.Printf("User code: %s\n", dcResp.UserCode)
	fmt.Printf("Verification URL: %s\n\n", dcResp.VerificationURI)
	fmt.Println("Waiting for authorization...")

	refreshToken, err := pollForToken(client, tokenBaseURL, tenant, clientID, clientSecret, dcResp, log)
	if err != nil {
		return nil, err
	}

	return &mstodo.Credentials{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RefreshToken: refreshToken,
		Tenant:       tenant,
	}, nil
}

func requestDeviceCode(client *http.Client, tokenBaseURL, tenant, clientID string) (*dto.DeviceCodeResponse, error) {
	endpoint := fmt.Sprintf("%s/%s/oauth2/v2.0/devicecode", tokenBaseURL, tenant)
	form := url.Values{
		"client_id": {clientID},
		"scope":     {deviceCodeScope},
	}
	resp, err := client.Post(endpoint, "application/x-www-form-urlencoded", strings.NewReader(form.Encode())) //nolint:noctx // CLI tool; no ctx cancellation needed
	if err != nil {
		return nil, fmt.Errorf("POST devicecode: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var dcResp dto.DeviceCodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&dcResp); err != nil {
		return nil, fmt.Errorf("decode devicecode response: %w", err)
	}
	if dcResp.Error != "" {
		return nil, fmt.Errorf("devicecode error: %s: %s", dcResp.Error, dcResp.ErrorDesc)
	}
	return &dcResp, nil
}

// pollForToken polls the token endpoint until authorization is complete or the device code expires.
func pollForToken(client *http.Client, tokenBaseURL, tenant, clientID, clientSecret string, dcResp *dto.DeviceCodeResponse, log *slog.Logger) (string, error) {
	tokenEndpoint := fmt.Sprintf("%s/%s/oauth2/v2.0/token", tokenBaseURL, tenant)
	interval := time.Duration(dcResp.Interval) * time.Second
	if interval < time.Second {
		interval = 5 * time.Second
	}
	deadline := time.Now().Add(time.Duration(dcResp.ExpiresIn) * time.Second)

	for time.Now().Before(deadline) {
		time.Sleep(interval)

		form := url.Values{
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
			"client_id":   {clientID},
			"device_code": {dcResp.DeviceCode},
		}
		if clientSecret != "" {
			form.Set("client_secret", clientSecret)
		}

		tok, pollErr := postToken(client, tokenEndpoint, form)
		if pollErr != nil {
			return "", pollErr
		}
		if tok.Error == "authorization_pending" {
			log.Debug("authorization pending")
			continue
		}
		if tok.Error == "slow_down" {
			interval += 5 * time.Second
			log.Debug("slow_down: increasing poll interval", "interval", interval)
			continue
		}
		if tok.Error == "expired_token" {
			return "", fmt.Errorf("device code expired — restart the auth flow")
		}
		if tok.Error == "access_denied" {
			return "", fmt.Errorf("user denied authorization")
		}
		if tok.Error != "" {
			return "", fmt.Errorf("token error: %s: %s", tok.Error, tok.ErrorDesc)
		}
		if tok.RefreshToken != "" {
			return tok.RefreshToken, nil
		}
	}
	return "", fmt.Errorf("timed out waiting for user authorization")
}

func postToken(client *http.Client, endpoint string, form url.Values) (*dto.TokenResponse, error) {
	resp, err := client.Post(endpoint, "application/x-www-form-urlencoded", strings.NewReader(form.Encode())) //nolint:noctx // CLI tool
	if err != nil {
		return nil, fmt.Errorf("POST token: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var tok dto.TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return nil, fmt.Errorf("decode token response: %w", err)
	}
	return &tok, nil
}
