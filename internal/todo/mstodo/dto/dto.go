// Package dto contains the JSON wire types for the Microsoft Graph To Do API v1.
// These structs are shared by both the real mstodo client and the mock server
// to ensure serialization is consistent and cannot drift between the two.
package dto

// TaskList is the OData paginated response from GET /me/todo/lists/{id}/tasks.
type TaskList struct {
	Value         []Task  `json:"value"`
	ODataNextLink *string `json:"@odata.nextLink,omitempty"`
}

// Task is a Microsoft To Do task as returned by the Graph API.
type Task struct {
	ID              string        `json:"id,omitempty"`
	Title           string        `json:"title,omitempty"`
	Status          string        `json:"status,omitempty"`
	Importance      string        `json:"importance,omitempty"`
	IsReminderOn    bool          `json:"isReminderOn,omitempty"`
	DueDateTime     *DateTimeZone `json:"dueDateTime,omitempty"`
	CreatedDateTime string        `json:"createdDateTime,omitempty"`
	Body            *ItemBody     `json:"body,omitempty"`
}

// DateTimeZone holds a date/time + timezone as used by MS Graph.
type DateTimeZone struct {
	DateTime string `json:"dateTime"`
	TimeZone string `json:"timeZone"`
}

// ItemBody holds the task body content.
type ItemBody struct {
	Content     string `json:"content,omitempty"`
	ContentType string `json:"contentType,omitempty"`
}

// CreateRequest is the request body for POST /me/todo/lists/{id}/tasks.
type CreateRequest struct {
	Title       string        `json:"title,omitempty"`
	Body        *ItemBody     `json:"body,omitempty"`
	DueDateTime *DateTimeZone `json:"dueDateTime,omitempty"`
	Importance  string        `json:"importance,omitempty"`
	Status      string        `json:"status,omitempty"`
}

// UpdateRequest is the request body for PATCH /me/todo/lists/{id}/tasks/{taskId}.
// Only non-empty fields are sent; omitted fields are left unchanged by the API.
type UpdateRequest struct {
	Title string `json:"title,omitempty"`
}

// TokenResponse is the OAuth2 token endpoint response.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Error        string `json:"error,omitempty"`
	ErrorDesc    string `json:"error_description,omitempty"`
}

// DeviceCodeResponse is the response from the devicecode endpoint.
type DeviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
	Message         string `json:"message"`
	Error           string `json:"error,omitempty"`
	ErrorDesc       string `json:"error_description,omitempty"`
}
