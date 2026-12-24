package repository // Part of the "repository" package

// Imports
import (
	"context"

	// Imports
	"projectsphere/ent"
	"projectsphere/ent/comment"
)

// Data shape: comment repository
type CommentRepository struct {
	client *ent.Client
}

// Create a new comment repository
func NewCommentRepository(client *ent.Client) *CommentRepository {
	// Return the result
	return &CommentRepository{client: client}
}

// ListByTask returns the comments of one task (oldest first) with the author loaded.
func (r *CommentRepository) ListByTask(ctx context.Context, tenantID, taskID int, o ListOptions) ([]*ent.Comment, int, error) {
	// Start a database query
	q := r.client.Comment.Query().Where(comment.TenantID(tenantID), comment.TaskID(taskID))

	// Call clone, get total
	total, err := q.Clone().Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Call with author, get items
	items, err := q.WithAuthor().

		// Sort the rows
		Order(ent.Asc(comment.FieldCreatedAt), ent.Asc(comment.FieldID)).

		// How many rows
		Limit(o.Limit).

		// How many to skip
		Offset(o.Offset).

		// Run it and get all rows
		All(ctx)

	// Return the result
	return items, total, err
}

// Get in tenant
func (r *CommentRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.Comment, error) {
	// Return the result
	return r.client.Comment.Query().

		// Filter the rows (WHERE)
		Where(comment.ID(id), comment.TenantID(tenantID)).
		WithAuthor().

		// Run it; expect exactly one
		Only(ctx)
}

// REPOSITORY: Add a new record
func (r *CommentRepository) Create(ctx context.Context, tenantID, taskID, authorID int, body string) (*ent.Comment, error) {
	// Start building a new row
	created, err := r.client.Comment.Create().

		// Set tenant ID
		SetTenantID(tenantID).

		// Set task ID
		SetTaskID(taskID).

		// Set author ID
		SetAuthorID(authorID).

		// Set body
		SetBody(body).

		// Save to the database
		Save(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Return the result
	return r.GetInTenant(ctx, tenantID, created.ID)
}

// REPOSITORY: Remove a record
func (r *CommentRepository) Delete(ctx context.Context, tenantID, id int) (int, error) {
	// Return the result
	return r.client.Comment.Delete().Where(comment.ID(id), comment.TenantID(tenantID)).Exec(ctx)
}
