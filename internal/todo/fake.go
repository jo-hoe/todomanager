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

// UpdateCall records a single call to UpdateTask for use in tests.
type UpdateCall struct {
	TaskID string
	Update TaskUpdate
}

// Fake is an in-memory implementation of Client for use in tests.
// It returns a preset list of tasks from ListTasks and records every
// MoveTask and UpdateTask call so tests can assert on them.
type Fake struct {
	mu    sync.Mutex
	tasks []Task
	// Moves records every MoveTask call.
	Moves []MoveCall
	// Updates records every UpdateTask call.
	Updates []UpdateCall
	// ListErr, if non-nil, is returned by ListTasks.
	ListErr error
	// MoveErr, if non-nil, is returned by MoveTask.
	MoveErr error
	// UpdateErr, if non-nil, is returned by UpdateTask.
	UpdateErr error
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

// UpdateTask records the call and returns UpdateErr if set.
func (f *Fake) UpdateTask(_ context.Context, taskID string, update TaskUpdate) error {
	if f.UpdateErr != nil {
		return f.UpdateErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Updates = append(f.Updates, UpdateCall{TaskID: taskID, Update: update})
	return nil
}
