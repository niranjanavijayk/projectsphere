package handler // Part of the "handler" package

// Imports
import (
	"projectsphere/ent"
	"projectsphere/internal/dto"
)

// To comment response
func toCommentResponse(c *ent.Comment) dto.CommentResponse {
	// Build r
	r := dto.CommentResponse{
		ID:        c.ID,        // Fill in id
		TaskID:    c.TaskID,    // Fill in task ID
		AuthorID:  c.AuthorID,  // Fill in author ID
		Body:      c.Body,      // Fill in body
		CreatedAt: c.CreatedAt, // Fill in created at
		UpdatedAt: c.UpdatedAt, // Fill in updated at
	}

	// Check the condition
	if c.Edges.Author != nil {
		// Set author name
		r.AuthorName = c.Edges.Author.Name
	}
	return r // Return the result
}

// To notification response
func toNotificationResponse(n *ent.Notification) dto.NotificationResponse {
	// Return the result
	return dto.NotificationResponse{
		ID:         n.ID,         // Fill in id
		Type:       n.Type,       // Fill in type
		Message:    n.Message,    // Fill in message
		IsRead:     n.IsRead,     // Fill in is read
		EntityType: n.EntityType, // Fill in entity type
		EntityID:   n.EntityID,   // Fill in entity ID
		CreatedAt:  n.CreatedAt,  // Fill in created at
	}
}

// To audit log response
func toAuditLogResponse(l *ent.AuditLog) dto.AuditLogResponse {
	// Return the result
	return dto.AuditLogResponse{
		ID:         l.ID,         // Fill in id
		ActorID:    l.ActorID,    // Fill in actor ID
		Action:     l.Action,     // Fill in action
		EntityType: l.EntityType, // Fill in entity type
		EntityID:   l.EntityID,   // Fill in entity ID
		Details:    l.Details,    // Fill in details
		CreatedAt:  l.CreatedAt,  // Fill in created at
	}
}
