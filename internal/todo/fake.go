package todo

import (
	"context"
	"sync"
)

// MoveCall records a single call to MoveTask for use in tests.
type MoveCall struct {
	TaskID string
	Target string
}

// Fake is an in-memory implementation of Client for use in tests.
// It returns a preset list of tasks from ListTasks and records every
// MoveTask call so tests can assert on them.
type Fake struct {
	mu    sync.Mutex
	tasks []Task
	Moves []MoveCall
	// ListErr, if non-nil, is returned by ListTasks.
	ListErr error
	// MoveErr, if non-nil, is returned by MoveTask.
	MoveErr error
}

// NewFake constructs a Fake client seeded with the given tasks.
func NewFake(tasks []Task) *Fake {
	return &Fake{tasks: tasks}
}

// ListTasks returns the preset tasks (ignoring sourceProjectID) or ListErr if set.
func (f *Fake) ListTasks(_ context.Context, _ string) ([]Task, error) {
	if f.ListErr != nil {
		return nil, f.ListErr
	}
	// Return a copy so callers cannot mutate the seed.
	out := make([]Task, len(f.tasks))
	copy(out, f.tasks)
	return out, nil
}

// MoveTask records the call and returns MoveErr if set.
func (f *Fake) MoveTask(_ context.Context, taskID, targetProjectID string) error {
	if f.MoveErr != nil {
		return f.MoveErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Moves = append(f.Moves, MoveCall{TaskID: taskID, Target: targetProjectID})
	return nil
}
