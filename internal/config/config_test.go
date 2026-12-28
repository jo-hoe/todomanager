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
