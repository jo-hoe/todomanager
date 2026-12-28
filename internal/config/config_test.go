package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jo-hoe/todomanager/internal/config"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestLoad_Valid(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
todoist:
  baseUrl: "http://localhost:8080"
features:
  - name: triage
    type: mover
    config:
      sourceProjectId: "1"
`)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Todoist.BaseURL != "http://localhost:8080" {
		t.Errorf("unexpected baseUrl: %s", cfg.Todoist.BaseURL)
	}
	if len(cfg.Features) != 1 {
		t.Errorf("want 1 feature, got %d", len(cfg.Features))
	}
}

func TestLoad_DefaultBaseURL(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
features:
  - name: triage
    type: mover
`)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Todoist.BaseURL != "https://api.todoist.com" {
		t.Errorf("want default baseUrl, got %s", cfg.Todoist.BaseURL)
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `{invalid yaml: [`)
	if _, err := config.Load(path); err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestLoad_NoFeatures(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `todoist: {}`)
	if _, err := config.Load(path); err == nil {
		t.Error("expected error for config with no features")
	}
}

func TestLoad_MissingFeatureName(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
features:
  - type: mover
`)
	if _, err := config.Load(path); err == nil {
		t.Error("expected error for feature with no name")
	}
}

func TestLoad_MissingFeatureType(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
features:
  - name: triage
`)
	if _, err := config.Load(path); err == nil {
		t.Error("expected error for feature with no type")
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	if _, err := config.Load("/nonexistent/path/config.yaml"); err == nil {
		t.Error("expected error for missing file")
	}
}

func TestLoadToken_Valid(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "token", "my-secret-token\n")
	token, err := config.LoadToken(path)
	if err != nil {
		t.Fatalf("LoadToken: %v", err)
	}
	if token != "my-secret-token" {
		t.Errorf("want 'my-secret-token', got %q", token)
	}
}

func TestLoadToken_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "token", "   \n")
	if _, err := config.LoadToken(path); err == nil {
		t.Error("expected error for empty token file")
	}
}

func TestLoadToken_FileNotFound(t *testing.T) {
	if _, err := config.LoadToken("/nonexistent/token"); err == nil {
		t.Error("expected error for missing token file")
	}
}

func TestLoad_MSTodoBackend_Valid(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
backend: mstodo
mstodo:
  baseUrl: "http://localhost:8080"
  tenant: "consumers"
  credentialsPath: "/run/secrets/mstodo/credentials"
features:
  - name: prettify
    type: emoji
    config:
      sourceProjectId: "1"
`)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Backend != config.BackendMSTodo {
		t.Errorf("want backend=mstodo, got %s", cfg.Backend)
	}
	if cfg.MSTodo.Tenant != "consumers" {
		t.Errorf("want tenant=consumers, got %s", cfg.MSTodo.Tenant)
	}
}

func TestLoad_InvalidBackend(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
backend: unknown
features:
  - name: x
    type: mover
`)
	if _, err := config.Load(path); err == nil {
		t.Error("expected error for unknown backend")
	}
}

func TestLoad_DefaultBackendIsTodoist(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
features:
  - name: x
    type: mover
`)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Backend != config.BackendTodoist {
		t.Errorf("want default backend=todoist, got %s", cfg.Backend)
	}
}

func TestLoadMSTodoCredentials_Valid(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "credentials", `{"clientId":"cid","refreshToken":"rt","tenant":"consumers"}`)
	creds, err := config.LoadMSTodoCredentials(path)
	if err != nil {
		t.Fatalf("LoadMSTodoCredentials: %v", err)
	}
	if creds.ClientID != "cid" {
		t.Errorf("want clientId=cid, got %s", creds.ClientID)
	}
	if creds.RefreshToken != "rt" {
		t.Errorf("want refreshToken=rt, got %s", creds.RefreshToken)
	}
}

func TestLoad_TodoistOAuthMode_Valid(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
todoist:
  authMode: oauth
  credentialsPath: "/run/secrets/todoist-oauth/credentials"
features:
  - name: prettify
    type: emoji
    config:
      sourceProjectId: "1"
`)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Todoist.AuthMode != config.AuthModeOAuth {
		t.Errorf("want authMode=oauth, got %s", cfg.Todoist.AuthMode)
	}
	if cfg.Todoist.CredentialsPath != "/run/secrets/todoist-oauth/credentials" {
		t.Errorf("unexpected credentialsPath: %s", cfg.Todoist.CredentialsPath)
	}
}

func TestLoad_InvalidAuthMode(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
todoist:
  authMode: badmode
features:
  - name: x
    type: mover
`)
	if _, err := config.Load(path); err == nil {
		t.Error("expected error for invalid authMode")
	}
}

func TestLoad_DefaultAuthModeIsToken(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "config.yaml", `
features:
  - name: x
    type: mover
`)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Todoist.AuthMode != config.AuthModeToken {
		t.Errorf("want default authMode=token, got %s", cfg.Todoist.AuthMode)
	}
}

func TestLoadTodoistOAuthCredentials_Valid(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "credentials", `{"clientId":"cid","clientSecret":"cs","refreshToken":"rt"}`)
	creds, err := config.LoadTodoistOAuthCredentials(path)
	if err != nil {
		t.Fatalf("LoadTodoistOAuthCredentials: %v", err)
	}
	if creds.ClientID != "cid" {
		t.Errorf("want clientId=cid, got %s", creds.ClientID)
	}
	if creds.RefreshToken != "rt" {
		t.Errorf("want refreshToken=rt, got %s", creds.RefreshToken)
	}
}

func TestLoadTodoistOAuthCredentials_MissingClientID(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "credentials", `{"refreshToken":"rt"}`)
	if _, err := config.LoadTodoistOAuthCredentials(path); err == nil {
		t.Error("expected error for missing clientId")
	}
}

func TestLoadTodoistOAuthCredentials_MissingRefreshToken(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "credentials", `{"clientId":"cid"}`)
	if _, err := config.LoadTodoistOAuthCredentials(path); err == nil {
		t.Error("expected error for missing refreshToken")
	}
}

func TestLoadTodoistOAuthCredentials_FileNotFound(t *testing.T) {
	if _, err := config.LoadTodoistOAuthCredentials("/nonexistent/creds"); err == nil {
		t.Error("expected error for missing credentials file")
	}
}

func TestLoadMSTodoCredentials_MissingClientID(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "credentials", `{"refreshToken":"rt"}`)
	if _, err := config.LoadMSTodoCredentials(path); err == nil {
		t.Error("expected error for missing clientId")
	}
}

func TestLoadMSTodoCredentials_MissingRefreshToken(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "credentials", `{"clientId":"cid"}`)
	if _, err := config.LoadMSTodoCredentials(path); err == nil {
		t.Error("expected error for missing refreshToken")
	}
}

func TestLoadMSTodoCredentials_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "credentials", `not-json`)
	if _, err := config.LoadMSTodoCredentials(path); err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestLoadMSTodoCredentials_FileNotFound(t *testing.T) {
	if _, err := config.LoadMSTodoCredentials("/nonexistent/credentials"); err == nil {
		t.Error("expected error for missing credentials file")
	}
}
