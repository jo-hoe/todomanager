// Package predicate defines the named, extensible vocabulary of task predicates.
// YAML config references predicates by name; the mover feature resolves names to
// functions at construction time, failing fast on unknown names.
package predicate

import (
	"fmt"

	"github.com/jo-hoe/todomanager/internal/todo"
)

// Predicate is a function that tests a property of a task.
type Predicate func(todo.Task) bool

// Registry maps stable YAML names to predicate functions.
// Add a new predicate by adding one entry to the map returned by BuiltIns.
type Registry map[string]Predicate

// Lookup returns the predicate registered under name, or an error if name is unknown.
func (r Registry) Lookup(name string) (Predicate, error) {
	p, ok := r[name]
	if !ok {
		return nil, fmt.Errorf("unknown predicate %q", name)
	}
	return p, nil
}

// BuiltIns returns the standard predicate registry.
// Extending the vocabulary requires adding exactly one entry here.
func BuiltIns() Registry {
	return Registry{
		"has-due-date":          func(t todo.Task) bool { return t.HasDueDate },
		"has-location-reminder": func(t todo.Task) bool { return t.IsLocationTriggered },
	}
}
