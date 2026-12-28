// Package mover implements the generic "move tasks matching rules" feature type.
// It is registered in internal/app under the YAML type name "mover".
package mover

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jo-hoe/todomanager/internal/feature/predicate"
	"github.com/jo-hoe/todomanager/internal/todo"
)

// Config is decoded from the YAML feature config: node for a mover instance.
type Config struct {
	SourceProjectID string       `yaml:"sourceProjectId"`
	Rules           []RuleConfig `yaml:"rules"`
}

// RuleConfig is a single entry in the rules list.
// Order in the list encodes precedence: the first matching rule wins.
type RuleConfig struct {
	// Predicate is a name looked up in the predicate.Registry (e.g. "has-due-date").
	Predicate       string `yaml:"predicate"`
	TargetProjectID string `yaml:"targetProjectId"`
}

// rule is the resolved internal form of a RuleConfig.
type rule struct {
	match  predicate.Predicate
	target string
}

// Feature is the mover feature instance.
type Feature struct {
	name   string
	client todo.Client
	source string
	rules  []rule
	log    *slog.Logger
}

// Name returns the instance name as declared in YAML.
func (f *Feature) Name() string { return f.name }

// Run lists tasks in the source project, classifies each one against the ordered
// rule list, and moves matching tasks to their target project.
// Errors from individual move calls are aggregated so a single failure does not
// abort the entire run; the job is designed to be re-run safely.
func (f *Feature) Run(ctx context.Context) error {
	tasks, err := f.client.ListTasks(ctx, f.source)
	if err != nil {
		return fmt.Errorf("list tasks in %s: %w", f.source, err)
	}

	var errs []error
	for _, t := range tasks {
		if err := ctx.Err(); err != nil {
			// Context cancelled (e.g. SIGTERM / activeDeadlineSeconds): stop cleanly.
			errs = append(errs, err)
			break
		}
		target, ok := classify(t, f.rules)
		if !ok || target == t.ProjectID {
			continue
		}
		if err := f.client.MoveTask(ctx, t.ID, target); err != nil {
			errs = append(errs, fmt.Errorf("move task %s: %w", t.ID, err))
		}
	}
	return errors.Join(errs...)
}

// classify returns the target project for t by evaluating rules in order.
// The first matching rule wins (order == precedence). Returns ("", false) when
// no rule matches. Cyclomatic complexity is O(1) regardless of rule count.
func classify(t todo.Task, rules []rule) (string, bool) {
	for _, r := range rules {
		if r.match(t) {
			return r.target, true
		}
	}
	return "", false
}
