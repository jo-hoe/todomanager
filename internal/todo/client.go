package todo

import (
	"context"
	"errors"
)

// ErrTaskNotCached is returned when a MoveTask or UpdateTask is called for a task
// that was not seen in a prior ListTasks call. Features always call ListTasks first,
// so this indicates a programming error or a race condition.
var ErrTaskNotCached = errors.New("task not found in cache")

// Client is the backend-agnostic interface for reading and modifying tasks.
// A backend (e.g. Todoist, MS To Do) implements this interface; features
// depend only on this interface, never on a concrete backend type.
type Client interface {
	// ListTasks returns all tasks in the given project. The implementation
	// is responsible for populating all derived fields on each Task.
	ListTasks(ctx context.Context, sourceProjectID string) ([]Task, error)

	// MoveTask moves the task identified by taskID into the project identified
	// by targetProjectID.
	MoveTask(ctx context.Context, taskID, targetProjectID string) error

	// UpdateTask updates mutable fields of a task. Only non-empty fields in
	// update are applied; omitted fields are left unchanged.
	UpdateTask(ctx context.Context, taskID string, update TaskUpdate) error
}

// TaskUpdate carries the mutable fields that can be changed on a task.
// Only populated fields are sent to the backend. Using a struct (rather than
// individual parameters) keeps the signature stable as more fields are added.
type TaskUpdate struct {
	// Content, when non-empty, sets the task title.
	Content string
}
