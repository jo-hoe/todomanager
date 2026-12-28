// Package main implements the mstodo-auth CLI tool that guides a user through
// the OAuth2 device-code flow to obtain a refresh token for Microsoft To Do.
// The resulting credentials.json file should be base64-encoded and provided
// as the mstodo.secrets.credentialsBase64 Helm value, or mounted directly.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/jo-hoe/todomanager/internal/todo/mstodo"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("mstodo-auth failed", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	var (
		clientID     = flag.String("client-id", "", "OAuth2 application (client) ID (required)")
		clientSecret = flag.String("client-secret", "", "OAuth2 client secret (empty for public clients)")
		tenant       = flag.String("tenant", "consumers", "OAuth2 tenant: common, consumers, organizations, or a tenant id")
		tokenBaseURL = flag.String("token-base-url", "https://login.microsoftonline.com", "Base URL for OAuth2 token endpoints (override for tests)")
		output       = flag.String("output", "credentials.json", "Path to write the credentials file")
	)
	flag.Parse()

	if *clientID == "" {
		return fmt.Errorf("--client-id is required")
	}

	httpClient := &http.Client{}
	creds, err := runDeviceCodeFlow(httpClient, *tokenBaseURL, *tenant, *clientID, *clientSecret, log)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(creds, "", "  ") //nolint:gosec // marshaling credentials to write to a user-specified output file is intentional
	if err != nil {
		return fmt.Errorf("marshal credentials: %w", err)
	}
	if err := os.WriteFile(*output, data, 0600); err != nil { //nolint:gosec // output path from trusted CLI flag
		return fmt.Errorf("write credentials to %s: %w", *output, err)
	}

	fmt.Printf("\nCredentials written to %s\n", *output)
	fmt.Println("\nNext steps:")
	fmt.Printf("  1. Base64-encode the file:  base64 -w0 %s\n", *output)
	fmt.Printf("  2. Set as Helm value:  --set mstodo.secrets.create=true --set mstodo.secrets.credentialsBase64=<base64>\n")
	fmt.Printf("  3. Or create a Secret manually:  kubectl create secret generic mstodo-creds --from-file=credentials=%s\n", *output)
	fmt.Println("\nNote: re-run this tool within 90 days or when the job fails with invalid_grant.")
	return nil
}

// MSTodoCredentials is a local alias to avoid circular imports in main.
type MSTodoCredentials = mstodo.Credentials
