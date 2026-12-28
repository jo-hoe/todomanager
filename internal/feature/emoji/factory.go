package emoji

import (
	"errors"
	"fmt"

	"github.com/jo-hoe/goemoji"
	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/feature"
)

const defaultMinWordLength = 4

// strategyFor maps the k8s-convention YAML strategy name to the corresponding
// goemoji strategy. Names are camelCase, independent of the library's type names.
func strategyFor(name string) (goemoji.EmojifyStrategy, error) {
	switch name {
	case "insertBefore", "":
		return goemoji.InsertBeforeString{}, nil
	case "insertAfter":
		return goemoji.InsertAfterString{}, nil
	case "replace":
		return goemoji.ReplaceSubstring{}, nil
	default:
		return nil, fmt.Errorf("emoji: unknown strategy %q; valid values: insertBefore, insertAfter, replace", name)
	}
}

// Factory is the emoji feature factory, registered under type "emoji".
// It decodes the per-instance config, validates all required fields, constructs
// the goemoji Emojifier once, and returns a ready-to-run Feature.
func Factory(deps feature.Deps, raw yaml.Node) (feature.Feature, error) {
	var cfg Config
	if err := raw.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("emoji: decode config: %w", err)
	}
	if cfg.SourceProjectID == "" {
		return nil, errors.New("emoji: sourceProjectId is required")
	}

	strategy, err := strategyFor(cfg.Strategy)
	if err != nil {
		return nil, err
	}

	minWordLength := defaultMinWordLength
	if cfg.MinWordLength != nil {
		if *cfg.MinWordLength < 0 {
			return nil, fmt.Errorf("emoji: minWordLength must not be negative, got %d", *cfg.MinWordLength)
		}
		minWordLength = *cfg.MinWordLength
	}

	emojifier, err := goemoji.NewEmojifier(strategy, minWordLength)
	if err != nil {
		return nil, fmt.Errorf("emoji: create emojifier: %w", err)
	}

	return &Feature{
		name:      deps.InstanceName,
		client:    deps.Client,
		source:    cfg.SourceProjectID,
		emojifier: emojifier,
		log:       deps.Log,
	}, nil
}
