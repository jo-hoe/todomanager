// Package feature defines the generic feature extensibility framework.
// A Feature is a self-contained unit of work (e.g. the mover). The Registry
// maps YAML type names to Factory functions. New feature types plug in by
// registering a Factory in internal/app — no existing code needs to change.
package feature

import (
	"context"
	"fmt"
	"log/slog"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/feature/predicate"
	"github.com/jo-hoe/todomanager/internal/todo"
)

// Deps holds the shared dependencies injected into every feature at construction.
type Deps struct {
	Client       todo.Client
	Predicates   predicate.Registry
	Log          *slog.Logger
	InstanceName string // the YAML `name` for this feature instance
}

// Feature is the interface every feature type must implement.
type Feature interface {
	// Name returns the instance name as declared in the YAML config.
	Name() string
	// Run executes the feature. It should respect ctx cancellation.
	Run(ctx context.Context) error
}

// Factory constructs a Feature from its per-instance deps and raw YAML config node.
// Each feature type registers exactly one Factory.
type Factory func(deps Deps, raw yaml.Node) (Feature, error)

// FeatureConfig mirrors one entry of the YAML `features:` list.
type FeatureConfig struct {
	Name   string    `yaml:"name"`
	Type   string    `yaml:"type"`
	Config yaml.Node `yaml:"config"`
}

// Registry maps YAML type names to their Factory functions.
type Registry map[string]Factory

// Build constructs the Feature for the given FeatureConfig using the registered Factory.
// Returns an error if the type is unknown or the factory fails.
func (r Registry) Build(fc FeatureConfig, base Deps) (Feature, error) {
	factory, ok := r[fc.Type]
	if !ok {
		return nil, fmt.Errorf("unknown feature type %q", fc.Type)
	}
	base.InstanceName = fc.Name
	return factory(base, fc.Config)
}
