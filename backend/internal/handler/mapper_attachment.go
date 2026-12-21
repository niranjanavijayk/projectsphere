package handler

import (
	"projectsphere/ent"
	"projectsphere/internal/dto"
)

func toAttachmentResponse(at *ent.Attachment) dto.AttachmentResponse {
	r := dto.AttachmentResponse{
		ID:           at.ID,
		TaskID:       at.TaskID,
		OriginalName: at.OriginalName,
		ContentType:  at.ContentType,
		SizeBytes:    at.SizeBytes,
		UploadedByID: at.UploadedByID,
		CreatedAt:    at.CreatedAt,
	}
	if at.Edges.UploadedBy != nil {
		r.UploadedByName = at.Edges.UploadedBy.Name
	}
	return r
}
