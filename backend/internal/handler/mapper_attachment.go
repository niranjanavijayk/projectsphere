package handler // Part of the "handler" package

// Imports
import (
	"projectsphere/ent"
	"projectsphere/internal/dto"
)

// To attachment response
func toAttachmentResponse(at *ent.Attachment) dto.AttachmentResponse {
	// Build r
	r := dto.AttachmentResponse{
		ID:           at.ID,           // Fill in id
		TaskID:       at.TaskID,       // Fill in task ID
		OriginalName: at.OriginalName, // Fill in original name
		ContentType:  at.ContentType,  // Fill in content type
		SizeBytes:    at.SizeBytes,    // Fill in size bytes
		UploadedByID: at.UploadedByID, // Fill in uploaded by ID
		CreatedAt:    at.CreatedAt,    // Fill in created at
	}

	// Check the condition
	if at.Edges.UploadedBy != nil {
		// Set uploaded by name
		r.UploadedByName = at.Edges.UploadedBy.Name
	}
	return r // Return the result
}
