package repository

import (
	"context"

	"projectsphere/ent"
	"projectsphere/ent/comment"
)

type CommentRepository struct {
	client *ent.Client
}

func NewCommentRepository(client *ent.Client) *CommentRepository {
	return &CommentRepository{client: client}
}

// ListByTask returns the comments of one task (oldest first) with the author loaded.
func (r *CommentRepository) ListByTask(ctx context.Context, tenantID, taskID int, o ListOptions) ([]*ent.Comment, int, error) {
	q := r.client.Comment.Query().Where(comment.TenantID(tenantID), comment.TaskID(taskID))
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.WithAuthor().
		Order(ent.Asc(comment.FieldCreatedAt), ent.Asc(comment.FieldID)).
		Limit(o.Limit).
		Offset(o.Offset).
		All(ctx)
	return items, total, err
}

func (r *CommentRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.Comment, error) {
	return r.client.Comment.Query().
		Where(comment.ID(id), comment.TenantID(tenantID)).
		WithAuthor().
		Only(ctx)
}

func (r *CommentRepository) Create(ctx context.Context, tenantID, taskID, authorID int, body string) (*ent.Comment, error) {
	created, err := r.client.Comment.Create().
		SetTenantID(tenantID).
		SetTaskID(taskID).
		SetAuthorID(authorID).
		SetBody(body).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.GetInTenant(ctx, tenantID, created.ID)
}

func (r *CommentRepository) Delete(ctx context.Context, tenantID, id int) (int, error) {
	return r.client.Comment.Delete().Where(comment.ID(id), comment.TenantID(tenantID)).Exec(ctx)
}
