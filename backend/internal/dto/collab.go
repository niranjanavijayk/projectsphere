package dto // Part of the "dto" package

// Imports
import "time"

// ---- comments ----

// Data shape: create comment request
type CreateCommentRequest struct {
	Body string `json:"body" binding:"required,max=5000"` // JSON field "body"
}

// Data shape: comment response
type CommentResponse struct {
	ID         int       `json:"id"`          // JSON field "id"
	TaskID     int       `json:"task_id"`     // JSON field "task_id"
	AuthorID   int       `json:"author_id"`   // JSON field "author_id"
	AuthorName string    `json:"author_name"` // JSON field "author_name"
	Body       string    `json:"body"`        // JSON field "body"
	CreatedAt  time.Time `json:"created_at"`  // JSON field "created_at"
	UpdatedAt  time.Time `json:"updated_at"`  // JSON field "updated_at"
}

// ---- notifications ----

// Data shape: notification response
type NotificationResponse struct {
	ID         int       `json:"id"`                    // JSON field "id"
	Type       string    `json:"type"`                  // JSON field "type"
	Message    string    `json:"message"`               // JSON field "message"
	IsRead     bool      `json:"is_read"`               // JSON field "is_read"
	EntityType string    `json:"entity_type,omitempty"` // JSON field "entity_type"
	EntityID   *int      `json:"entity_id,omitempty"`   // JSON field "entity_id"
	CreatedAt  time.Time `json:"created_at"`            // JSON field "created_at"
}

// ---- audit log ----

// Data shape: audit log response
type AuditLogResponse struct {
	ID         int            `json:"id"`                  // JSON field "id"
	ActorID    *int           `json:"actor_id,omitempty"`  // JSON field "actor_id"
	Action     string         `json:"action"`              // JSON field "action"
	EntityType string         `json:"entity_type"`         // JSON field "entity_type"
	EntityID   *int           `json:"entity_id,omitempty"` // JSON field "entity_id"
	Details    map[string]any `json:"details,omitempty"`   // JSON field "details"
	CreatedAt  time.Time      `json:"created_at"`          // JSON field "created_at"
}
