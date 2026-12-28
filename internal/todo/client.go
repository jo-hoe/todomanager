package todo

import "context"

// Client is the backend-agnostic interface for reading and moving tasks.
// A backend (e.g. Todoist, MS To Do) implements this interface; features
// depend only on this interface, never on a concrete backend type.
type Client interface {
	// ListTasks returns all tasks in the given project. The implementation
	// is responsible for populating all derived fields on each Task.
	ListTasks(ctx context.Context, sourceProjectID string) ([]Task, error)

	// MoveTask moves the task identified by taskID into the project identified
	// by targetProjectID.
	MoveTask(ctx context.Context, taskID, targetProjectID string) error
}
