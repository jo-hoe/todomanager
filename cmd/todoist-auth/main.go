// Package main implements the todoist-auth CLI tool that guides a user through
// the OAuth2 authorization-code flow to obtain a Todoist refresh token.
// The resulting credentials.json file should be base64-encoded and provided
// as the todoist.secrets.credentialsBase64 Helm value, or mounted directly.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/jo-hoe/todomanager/internal/todo/todoist"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("todoist-auth failed", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	var (
		clientID     = flag.String("client-id", "", "OAuth2 application (client) ID (required)")
		clientSecret = flag.String("client-secret", "", "OAuth2 client secret (required)")
		port         = flag.Int("port", 8127, "Local port for the OAuth2 redirect callback server")
		authBaseURL  = flag.String("auth-base-url", "https://app.todoist.com", "Base URL for the OAuth2 authorize endpoint (override for tests)")
		tokenBaseURL = flag.String("token-base-url", "https://api.todoist.com", "Base URL for the OAuth2 token endpoint (override for tests)")
		output       = flag.String("output", "credentials.json", "Path to write the credentials file")
	)
	flag.Parse()

	if *clientID == "" {
		return fmt.Errorf("--client-id is required")
	}
	if *clientSecret == "" {
		return fmt.Errorf("--client-secret is required")
	}

	cfg := oauthFlowConfig{
		ClientID:     *clientID,
		ClientSecret: *clientSecret,
		Port:         *port,
		AuthBaseURL:  *authBaseURL,
		TokenBaseURL: *tokenBaseURL,
	}

	creds, err := runOAuthFlow(context.Background(), http.DefaultClient, cfg, log)
	if err != nil {
		return err
	}

	if err := writeCredentials(*output, creds); err != nil {
		return err
	}

	fmt.Printf("\nCredentials written to %s\n", *output)
	fmt.Println("\nNext steps:")
	fmt.Printf("  1. Base64-encode the file:  base64 -w0 %s\n", *output)
	fmt.Printf("  2. Set as Helm value (create mode):  --set todoist.secrets.create=true --set todoist.secrets.credentialsBase64=<base64>\n")
	fmt.Printf("  3. Update your config to use oauth:  todoist.authMode: oauth\n")
	fmt.Printf("  4. Or create a Secret manually:  kubectl create secret generic todoist-oauth --from-file=credentials=%s\n", *output)
	return nil
}

// MarshalableCredentials exposes the todoist.Credentials type for use in main.
type MarshalableCredentials = todoist.Credentials
