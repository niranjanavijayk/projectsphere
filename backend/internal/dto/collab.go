package dto

import "time"

// ---- comments ----

type CreateCommentRequest struct {
	Body string `json:"body" binding:"required,max=5000"`
}

type CommentResponse struct {
	ID         int       `json:"id"`
	TaskID     int       `json:"task_id"`
	AuthorID   int       `json:"author_id"`
	AuthorName string    `json:"author_name"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ---- notifications ----

type NotificationResponse struct {
	ID         int       `json:"id"`
	Type       string    `json:"type"`
	Message    string    `json:"message"`
	IsRead     bool      `json:"is_read"`
	EntityType string    `json:"entity_type,omitempty"`
	EntityID   *int      `json:"entity_id,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// ---- audit log ----

type AuditLogResponse struct {
	ID         int            `json:"id"`
	ActorID    *int           `json:"actor_id,omitempty"`
	Action     string         `json:"action"`
	EntityType string         `json:"entity_type"`
	EntityID   *int           `json:"entity_id,omitempty"`
	Details    map[string]any `json:"details,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}
