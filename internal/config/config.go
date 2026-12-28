// Package config handles loading and validating the application configuration.
// All configuration is delivered as mounted files:
//   - The YAML config is mounted at CONFIG_PATH (default /run/config/config.yaml).
//   - Secrets (Todoist token, mstodo credentials) are separate mounted files and
//     are never stored in the YAML config or in environment variables.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/feature"
	"github.com/jo-hoe/todomanager/internal/todo/mstodo"
	"github.com/jo-hoe/todomanager/internal/todo/todoist"
)

const (
	defaultTodoistBaseURL = "https://api.todoist.com"
	// BackendTodoist selects the Todoist backend.
	BackendTodoist = "todoist"
	// BackendMSTodo selects the Microsoft To Do backend.
	BackendMSTodo = "mstodo"
	// AuthModeToken selects personal-token authentication.
	AuthModeToken = "token"
	// AuthModeOAuth selects OAuth2 refresh-token authentication.
	AuthModeOAuth = "oauth"
)

// TodoistConfig holds connection settings for the Todoist backend.
type TodoistConfig struct {
	// BaseURL is the root URL of the Todoist API.
	// Defaults to https://api.todoist.com. Override to point at the mock in E2E.
	BaseURL string `yaml:"baseUrl"`
	// AuthMode selects the authentication mode: "token" (default) or "oauth".
	// token: personal API token mounted as a file (TOKEN_PATH env or /run/secrets/todoist/token).
	// oauth: OAuth2 refresh-token flow; credentials mounted at CredentialsPath.
	AuthMode string `yaml:"authMode"`
	// TokenURL is the OAuth2 token endpoint override for tests.
	// Defaults to https://api.todoist.com/oauth/access_token when empty.
	TokenURL string `yaml:"tokenUrl"`
	// CredentialsPath is the path to the mounted OAuth2 credentials JSON file.
	// Defaults to /run/secrets/todoist-oauth/credentials when empty.
	// Only used when AuthMode is "oauth".
	CredentialsPath string `yaml:"credentialsPath"`
}

// MSTodoConfig holds connection settings for the Microsoft To Do backend.
type MSTodoConfig struct {
	// BaseURL is the root URL of the Microsoft Graph API.
	// Defaults to https://graph.microsoft.com/v1.0 when empty.
	BaseURL string `yaml:"baseUrl"`
	// TokenURL is the base URL for OAuth2 token endpoints.
	// Defaults to https://login.microsoftonline.com when empty.
	// Override in tests to point at the token mock.
	TokenURL string `yaml:"tokenUrl"`
	// Tenant is the OAuth2 tenant: common, consumers, organizations, or a tenant id.
	// Defaults to "consumers" when empty.
	Tenant string `yaml:"tenant"`
	// CredentialsPath is the path to the mounted credentials JSON file.
	// Defaults to /run/secrets/mstodo/credentials when empty.
	CredentialsPath string `yaml:"credentialsPath"`
}

// Config is the top-level application configuration loaded from the YAML file.
type Config struct {
	// Backend selects the active backend: "todoist" (default) or "mstodo".
	Backend  string           `yaml:"backend"`
	Todoist  TodoistConfig    `yaml:"todoist"`
	MSTodo   MSTodoConfig     `yaml:"mstodo"`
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
	applyDefaults(&cfg)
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

// LoadMSTodoCredentials reads and parses the mstodo credentials JSON file at path.
// The returned struct is owned by the mstodo package to avoid an import cycle between
// config and the backend packages.
func LoadMSTodoCredentials(path string) (*mstodo.Credentials, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path comes from a trusted env var, not user input
	if err != nil {
		return nil, fmt.Errorf("config: read mstodo credentials from %s: %w", path, err)
	}
	var creds mstodo.Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, fmt.Errorf("config: parse mstodo credentials from %s: %w", path, err)
	}
	if creds.ClientID == "" {
		return nil, fmt.Errorf("config: mstodo credentials in %s: clientId is required", path)
	}
	if creds.RefreshToken == "" {
		return nil, fmt.Errorf("config: mstodo credentials in %s: refreshToken is required", path)
	}
	return &creds, nil
}

// LoadTodoistOAuthCredentials reads and parses the Todoist OAuth2 credentials JSON file at path.
// The returned struct is owned by the todoist package to avoid an import cycle.
func LoadTodoistOAuthCredentials(path string) (*todoist.Credentials, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path comes from a trusted env var, not user input
	if err != nil {
		return nil, fmt.Errorf("config: read todoist oauth credentials from %s: %w", path, err)
	}
	var creds todoist.Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, fmt.Errorf("config: parse todoist oauth credentials from %s: %w", path, err)
	}
	if creds.ClientID == "" {
		return nil, fmt.Errorf("config: todoist oauth credentials in %s: clientId is required", path)
	}
	if creds.RefreshToken == "" {
		return nil, fmt.Errorf("config: todoist oauth credentials in %s: refreshToken is required", path)
	}
	return &creds, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Backend == "" {
		cfg.Backend = BackendTodoist
	}
	if cfg.Todoist.BaseURL == "" {
		cfg.Todoist.BaseURL = defaultTodoistBaseURL
	}
	if cfg.Todoist.AuthMode == "" {
		cfg.Todoist.AuthMode = AuthModeToken
	}
}

func validate(cfg *Config) error {
	var errs []error
	switch cfg.Backend {
	case BackendTodoist, BackendMSTodo:
		// valid
	default:
		errs = append(errs, fmt.Errorf("backend %q is not supported; valid values: todoist, mstodo", cfg.Backend))
	}
	if cfg.Backend == BackendTodoist {
		switch cfg.Todoist.AuthMode {
		case AuthModeToken, AuthModeOAuth:
			// valid
		default:
			errs = append(errs, fmt.Errorf("todoist.authMode %q is not supported; valid values: token, oauth", cfg.Todoist.AuthMode))
		}
	}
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
