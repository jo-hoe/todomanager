// Package todo defines the backend-agnostic domain types for task management.
package todo

// Task is a backend-agnostic representation of a to-do task.
// Boolean fields carry derived facts; the client implementation is responsible
// for populating them from the backend's raw data.
type Task struct {
	// ID is the unique identifier for the task (opaque string).
	ID string
	// ProjectID is the identifier of the project the task currently belongs to.
	ProjectID string
	// Content is the display text / title of the task.
	Content string
	// HasDueDate is true when the task has a due date set.
	HasDueDate bool
	// IsLocationTriggered is true when the task has a location-based reminder attached.
	IsLocationTriggered bool
}
