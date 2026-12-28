// Package wire contains the JSON wire types for the Todoist unified API v1.
// These structs are shared by both the real Todoist client and the mock server
// to ensure serialization is consistent and cannot drift between the two.
package wire

// TaskList is the paginated response from GET /api/v1/tasks.
type TaskList struct {
	Results    []Task  `json:"results"`
	NextCursor *string `json:"next_cursor"`
}

// Task is a Todoist task as returned by the API.
type Task struct {
	ID        string   `json:"id"`
	ProjectID string   `json:"project_id"`
	Content   string   `json:"content"`
	Due       *Due     `json:"due"`
	Labels    []string `json:"labels"`
	SectionID string   `json:"section_id"`
	ParentID  string   `json:"parent_id"`
}

// Due holds the due date information for a task.
type Due struct {
	Date string `json:"date"`
}

// ReminderList is the paginated response from GET /api/v1/location_reminders.
type ReminderList struct {
	Results    []Reminder `json:"results"`
	NextCursor *string    `json:"next_cursor"`
}

// Reminder is a location-based reminder as returned by the API.
type Reminder struct {
	ID         string  `json:"id"`
	ItemID     string  `json:"item_id"`
	Type       string  `json:"type"`
	LocLat     float64 `json:"loc_lat"`
	LocLong    float64 `json:"loc_long"`
	LocTrigger string  `json:"loc_trigger"`
	Radius     float64 `json:"radius"`
}

// MoveRequest is the request body for POST /api/v1/tasks/{id}/move.
type MoveRequest struct {
	ProjectID string `json:"project_id"`
}

// UpdateRequest is the request body for POST /api/v1/tasks/{id}.
// Only non-empty fields are sent; omitted fields are left unchanged by the API.
type UpdateRequest struct {
	Content string `json:"content,omitempty"`
}
