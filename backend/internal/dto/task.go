package dto

import "time"

type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required,max=250"`
	Description string     `json:"description" binding:"omitempty,max=5000"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	DueDate     *time.Time `json:"due_date"`
	AssigneeID  *int       `json:"assignee_id" binding:"omitempty,gt=0"`
}

// UpdateTaskRequest: managers may send any field, an assignee may send only "status".
type UpdateTaskRequest struct {
	Title        *string    `json:"title" binding:"omitempty,min=1,max=250"`
	Description  *string    `json:"description" binding:"omitempty,max=5000"`
	Status       *string    `json:"status" binding:"omitempty,oneof=todo in_progress in_review done"`
	Priority     *string    `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	DueDate      *time.Time `json:"due_date"`
	ClearDueDate bool       `json:"clear_due_date"`
	AssigneeID   *int       `json:"assignee_id" binding:"omitempty,gt=0"`
	Unassign     bool       `json:"unassign"`
}

type TaskResponse struct {
	ID          int        `json:"id"`
	ProjectID   int        `json:"project_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	AssigneeID  *int       `json:"assignee_id,omitempty"`
	CreatorID   int        `json:"creator_id"`
	Overdue     bool       `json:"overdue"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
