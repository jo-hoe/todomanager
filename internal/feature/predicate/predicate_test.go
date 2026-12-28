package predicate_test

import (
	"testing"

	"github.com/jo-hoe/todomanager/internal/feature/predicate"
	"github.com/jo-hoe/todomanager/internal/todo"
)

func TestBuiltIns_ContainsExpectedPredicates(t *testing.T) {
	reg := predicate.BuiltIns()
	for _, name := range []string{"has-due-date", "has-location-reminder"} {
		if _, err := reg.Lookup(name); err != nil {
			t.Errorf("BuiltIns missing predicate %q: %v", name, err)
		}
	}
}

func TestLookup_UnknownName(t *testing.T) {
	reg := predicate.BuiltIns()
	if _, err := reg.Lookup("does-not-exist"); err == nil {
		t.Error("expected error for unknown predicate name")
	}
}

func TestHasDueDate(t *testing.T) {
	reg := predicate.BuiltIns()
	p, _ := reg.Lookup("has-due-date")

	if !p(todo.Task{HasDueDate: true}) {
		t.Error("has-due-date: want true for task with due date")
	}
	if p(todo.Task{HasDueDate: false}) {
		t.Error("has-due-date: want false for task without due date")
	}
}

func TestHasLocationReminder(t *testing.T) {
	reg := predicate.BuiltIns()
	p, _ := reg.Lookup("has-location-reminder")

	if !p(todo.Task{IsLocationTriggered: true}) {
		t.Error("has-location-reminder: want true for task with location reminder")
	}
	if p(todo.Task{IsLocationTriggered: false}) {
		t.Error("has-location-reminder: want false for task without location reminder")
	}
}
