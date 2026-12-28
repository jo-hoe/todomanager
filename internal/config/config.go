// Package config handles loading and validating the application configuration.
// All configuration is delivered as mounted files:
//   - The YAML config is mounted at CONFIG_PATH (default /run/config/config.yaml).
//   - The Todoist API token is mounted as a file at TOKEN_PATH
//     (default /run/secrets/todoist/token).
//
// The token is never stored in the YAML config and never read from an environment
// variable, to avoid leakage via /proc, crash dumps, or child processes.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/feature"
)

const defaultBaseURL = "https://api.todoist.com"

// TodoistConfig holds connection settings for the Todoist backend.
type TodoistConfig struct {
	// BaseURL is the root URL of the Todoist API.
	// Defaults to https://api.todoist.com. Override to point at the mock in E2E.
	BaseURL string `yaml:"baseUrl"`
}

// Config is the top-level application configuration loaded from the YAML file.
type Config struct {
	Todoist  TodoistConfig    `yaml:"todoist"`
	Features []feature.Config `yaml:"features"`
}

// Load reads and validates the YAML config file at path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path comes from a trusted env var, not user input
	if err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config: parse %s: %w", path, err)
	}
	if cfg.Todoist.BaseURL == "" {
		cfg.Todoist.BaseURL = defaultBaseURL
	}
	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return &cfg, nil
}

// LoadToken reads the Todoist API token from the mounted secret file at tokenPath.
// The token is trimmed of surrounding whitespace. Returns an error if the file
// is missing or the resulting value is empty.
func LoadToken(tokenPath string) (string, error) {
	data, err := os.ReadFile(tokenPath) //nolint:gosec // tokenPath comes from a trusted env var, not user input
	if err != nil {
		return "", fmt.Errorf("config: read token from %s: %w", tokenPath, err)
	}
	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", fmt.Errorf("config: token file %s is empty", tokenPath)
	}
	return token, nil
}

func validate(cfg *Config) error {
	var errs []error
	if len(cfg.Features) == 0 {
		errs = append(errs, errors.New("at least one feature must be configured"))
	}
	for i, fc := range cfg.Features {
		if fc.Name == "" {
			errs = append(errs, fmt.Errorf("feature[%d]: name is required", i))
		}
		if fc.Type == "" {
			errs = append(errs, fmt.Errorf("feature[%d] %q: type is required", i, fc.Name))
		}
	}
	return errors.Join(errs...)
}
