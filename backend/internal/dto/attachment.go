package dto

import "time"

type AttachmentResponse struct {
	ID             int       `json:"id"`
	TaskID         int       `json:"task_id"`
	OriginalName   string    `json:"original_name"`
	ContentType    string    `json:"content_type"`
	SizeBytes      int64     `json:"size_bytes"`
	UploadedByID   int       `json:"uploaded_by_id"`
	UploadedByName string    `json:"uploaded_by_name"`
	CreatedAt      time.Time `json:"created_at"`
}
