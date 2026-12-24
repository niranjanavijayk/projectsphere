package dto // Part of the "dto" package

// Imports
import "time"

// Data shape: attachment response
type AttachmentResponse struct {
	ID             int       `json:"id"`               // JSON field "id"
	TaskID         int       `json:"task_id"`          // JSON field "task_id"
	OriginalName   string    `json:"original_name"`    // JSON field "original_name"
	ContentType    string    `json:"content_type"`     // JSON field "content_type"
	SizeBytes      int64     `json:"size_bytes"`       // JSON field "size_bytes"
	UploadedByID   int       `json:"uploaded_by_id"`   // JSON field "uploaded_by_id"
	UploadedByName string    `json:"uploaded_by_name"` // JSON field "uploaded_by_name"
	CreatedAt      time.Time `json:"created_at"`       // JSON field "created_at"
}
