package service // Part of the "service" package

// Imports
import (
	"context"
	"fmt"
	"strings"

	// Imports
	"projectsphere/ent"
	"projectsphere/internal/dto"
	"projectsphere/internal/repository"
)

// Data shape: comment service
type CommentService struct {
	comments *repository.CommentRepository
	tasks    *TaskService
	notify   *NotificationService
	audit    *AuditService
}

// Create a new comment service
func NewCommentService(comments *repository.CommentRepository, tasks *TaskService, notify *NotificationService, audit *AuditService) *CommentService {
	// Return the result
	return &CommentService{comments: comments, tasks: tasks, notify: notify, audit: audit}
}

// List: anyone who may see the task may read its comments (loadTask answers "not found" otherwise).
func (s *CommentService) List(ctx context.Context, a Actor, taskID int, o ListOptions) ([]*ent.Comment, int, error) {
	// Load it only if this user may see it
	if _, _, err := s.tasks.loadTask(ctx, a, taskID); err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Call list by task and get results
	items, total, err := s.comments.ListByTask(ctx, a.TenantID, taskID, o)

	// Return the result
	return items, total, translate(err)
}

// SERVICE: Add a new record
func (s *CommentService) Create(ctx context.Context, a Actor, taskID int, req dto.CreateCommentRequest) (*ent.Comment, error) {
	// Load it only if this user may see it
	t, p, err := s.tasks.loadTask(ctx, a, taskID)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Body comes from trim space
	body := strings.TrimSpace(req.Body)

	// Check the condition
	if body == "" {
		// Stop with a "invalid" error
		return nil, invalid("comment cannot be empty")
	}

	// Call create, get c
	c, err := s.comments.Create(ctx, a.TenantID, t.ID, a.UserID, body)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Write an audit log line
	s.audit.Record(ctx, a, "comment.created", "comment", c.ID, map[string]any{"task_id": t.ID})

	// Tell the people who care about this task (never the author).
	recipients := []int{p.ManagerID, t.CreatorID}

	// Was assignee ID sent?
	if t.AssigneeID != nil {
		// Recipients comes from append
		recipients = append(recipients, *t.AssigneeID)
	}

	// Keep a value in author
	author := "Someone"

	// Check the condition
	if c.Edges.Author != nil {
		// Keep a value in author
		author = c.Edges.Author.Name
	}
	// Send an in-app notification
	s.notify.NotifyMany(ctx, a, recipients, "comment_added",
		fmt.Sprintf("%s commented on task \"%s\"", author, t.Title), "task", t.ID)

	// Return the result
	return c, nil
}

// Delete: the author or an Org Admin may delete a comment.
func (s *CommentService) Delete(ctx context.Context, a Actor, id int) error {
	// Call get in tenant, get c
	c, err := s.comments.GetInTenant(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}
	// If the actor may not even see the task, the comment does not exist for them.
	if _, _, err := s.tasks.loadTask(ctx, a, c.TaskID); err != nil {
		// Stop with a "not found" error
		return notFound("comment not found")
	}
	// Check: is the caller not an Organization Admin?
	if !a.IsOrgAdmin() && c.AuthorID != a.UserID {
		// Stop with a "forbidden" error
		return forbidden("you can only delete your own comments")
	}

	// Call delete, get n
	n, err := s.comments.Delete(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if n == 0 {
		// Stop with a "not found" error
		return notFound("comment not found")
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "comment.deleted", "comment", id, map[string]any{"task_id": c.TaskID})
	return nil // Finished with no error
}
