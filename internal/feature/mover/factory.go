package mover

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/feature"
)

// Factory is the mover feature factory, registered under type "mover".
// It decodes the per-instance config, resolves predicate names, validates
// all required fields, and returns a ready-to-run Feature.
func Factory(deps feature.Deps, raw yaml.Node) (feature.Feature, error) {
	var cfg Config
	if err := raw.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("mover: decode config: %w", err)
	}
	if cfg.SourceProjectID == "" {
		return nil, errors.New("mover: sourceProjectId is required")
	}
	if len(cfg.Rules) == 0 {
		return nil, errors.New("mover: at least one rule is required")
	}

	rules := make([]rule, 0, len(cfg.Rules))
	for _, rc := range cfg.Rules {
		p, err := deps.Predicates.Lookup(rc.Predicate)
		if err != nil {
			return nil, fmt.Errorf("mover: rule predicate: %w", err)
		}
		if rc.TargetProjectID == "" {
			return nil, fmt.Errorf("mover: rule %q: targetProjectId is required", rc.Predicate)
		}
		rules = append(rules, rule{match: p, target: rc.TargetProjectID})
	}

	return &Feature{
		name:   deps.InstanceName,
		client: deps.Client,
		source: cfg.SourceProjectID,
		rules:  rules,
		log:    deps.Log,
	}, nil
}
