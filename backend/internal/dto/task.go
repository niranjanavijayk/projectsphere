package dto // Part of the "dto" package

// Imports
import "time"

// Data shape: create task request
type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required,max=250"`         // JSON field "title"
	Description string `json:"description" binding:"omitempty,max=5000"` // JSON field "description"

	// JSON field "priority"
	Priority   string     `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	DueDate    *time.Time `json:"due_date"`                             // JSON field "due_date"
	AssigneeID *int       `json:"assignee_id" binding:"omitempty,gt=0"` // JSON field "assignee_id"
}

// UpdateTaskRequest: managers may send any field, an assignee may send only "status".
type UpdateTaskRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=1,max=250"`  // JSON field "title"
	Description *string `json:"description" binding:"omitempty,max=5000"` // JSON field "description"

	// JSON field "status"
	Status *string `json:"status" binding:"omitempty,oneof=todo in_progress in_review done"`
	// JSON field "priority"
	Priority     *string    `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	DueDate      *time.Time `json:"due_date"`                             // JSON field "due_date"
	ClearDueDate bool       `json:"clear_due_date"`                       // JSON field "clear_due_date"
	AssigneeID   *int       `json:"assignee_id" binding:"omitempty,gt=0"` // JSON field "assignee_id"
	Unassign     bool       `json:"unassign"`                             // JSON field "unassign"
}

// Data shape: task response
type TaskResponse struct {
	ID          int        `json:"id"`                    // JSON field "id"
	ProjectID   int        `json:"project_id"`            // JSON field "project_id"
	Title       string     `json:"title"`                 // JSON field "title"
	Description string     `json:"description"`           // JSON field "description"
	Status      string     `json:"status"`                // JSON field "status"
	Priority    string     `json:"priority"`              // JSON field "priority"
	DueDate     *time.Time `json:"due_date,omitempty"`    // JSON field "due_date"
	AssigneeID  *int       `json:"assignee_id,omitempty"` // JSON field "assignee_id"
	CreatorID   int        `json:"creator_id"`            // JSON field "creator_id"
	Overdue     bool       `json:"overdue"`               // JSON field "overdue"
	CreatedAt   time.Time  `json:"created_at"`            // JSON field "created_at"
	UpdatedAt   time.Time  `json:"updated_at"`            // JSON field "updated_at"
}
