package service

import (
	"context"
	"fmt"
	"strings"

	"projectsphere/ent"
	"projectsphere/internal/dto"
	"projectsphere/internal/repository"
)

type CommentService struct {
	comments *repository.CommentRepository
	tasks    *TaskService
	notify   *NotificationService
	audit    *AuditService
}

func NewCommentService(comments *repository.CommentRepository, tasks *TaskService, notify *NotificationService, audit *AuditService) *CommentService {
	return &CommentService{comments: comments, tasks: tasks, notify: notify, audit: audit}
}

// List: anyone who may see the task may read its comments (loadTask answers "not found" otherwise).
func (s *CommentService) List(ctx context.Context, a Actor, taskID int, o ListOptions) ([]*ent.Comment, int, error) {
	if _, _, err := s.tasks.loadTask(ctx, a, taskID); err != nil {
		return nil, 0, err
	}
	items, total, err := s.comments.ListByTask(ctx, a.TenantID, taskID, o)
	return items, total, translate(err)
}

func (s *CommentService) Create(ctx context.Context, a Actor, taskID int, req dto.CreateCommentRequest) (*ent.Comment, error) {
	t, p, err := s.tasks.loadTask(ctx, a, taskID)
	if err != nil {
		return nil, err
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		return nil, invalid("comment cannot be empty")
	}
	c, err := s.comments.Create(ctx, a.TenantID, t.ID, a.UserID, body)
	if err != nil {
		return nil, translate(err)
	}

	s.audit.Record(ctx, a, "comment.created", "comment", c.ID, map[string]any{"task_id": t.ID})

	// Tell the people who care about this task (never the author).
	recipients := []int{p.ManagerID, t.CreatorID}
	if t.AssigneeID != nil {
		recipients = append(recipients, *t.AssigneeID)
	}
	author := "Someone"
	if c.Edges.Author != nil {
		author = c.Edges.Author.Name
	}
	s.notify.NotifyMany(ctx, a, recipients, "comment_added",
		fmt.Sprintf("%s commented on task \"%s\"", author, t.Title), "task", t.ID)
	return c, nil
}

// Delete: the author or an Org Admin may delete a comment.
func (s *CommentService) Delete(ctx context.Context, a Actor, id int) error {
	c, err := s.comments.GetInTenant(ctx, a.TenantID, id)
	if err != nil {
		return translate(err)
	}
	// If the actor may not even see the task, the comment does not exist for them.
	if _, _, err := s.tasks.loadTask(ctx, a, c.TaskID); err != nil {
		return notFound("comment not found")
	}
	if !a.IsOrgAdmin() && c.AuthorID != a.UserID {
		return forbidden("you can only delete your own comments")
	}
	n, err := s.comments.Delete(ctx, a.TenantID, id)
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return notFound("comment not found")
	}
	s.audit.Record(ctx, a, "comment.deleted", "comment", id, map[string]any{"task_id": c.TaskID})
	return nil
}
