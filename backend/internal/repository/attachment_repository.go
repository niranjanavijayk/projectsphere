package repository // Part of the "repository" package

// Imports
import (
	"context"

	// Imports
	"projectsphere/ent"
	"projectsphere/ent/attachment"
)

// Data shape: attachment repository
type AttachmentRepository struct {
	client *ent.Client
}

// Create a new attachment repository
func NewAttachmentRepository(client *ent.Client) *AttachmentRepository {
	// Return the result
	return &AttachmentRepository{client: client}
}

// Data shape: attachment input
type AttachmentInput struct {
	TaskID       int    // Field: task ID
	UploadedByID int    // Field: uploaded by ID
	OriginalName string // Field: original name
	StoredName   string // Field: stored name
	ContentType  string // Field: content type
	SizeBytes    int64  // Field: size bytes
}

// ListByTask returns the files of one task (newest first) with the uploader loaded.
func (r *AttachmentRepository) ListByTask(ctx context.Context, tenantID, taskID int, o ListOptions) ([]*ent.Attachment, int, error) {
	// Start a database query
	q := r.client.Attachment.Query().Where(attachment.TenantID(tenantID), attachment.TaskID(taskID))

	// Call clone, get total
	total, err := q.Clone().Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Call with uploaded by, get items
	items, err := q.WithUploadedBy().

		// Sort the rows
		Order(ent.Desc(attachment.FieldCreatedAt), ent.Desc(attachment.FieldID)).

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
func (r *AttachmentRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.Attachment, error) {
	// Return the result
	return r.client.Attachment.Query().

		// Filter the rows (WHERE)
		Where(attachment.ID(id), attachment.TenantID(tenantID)).
		WithUploadedBy().

		// Run it; expect exactly one
		Only(ctx)
}

// REPOSITORY: Add a new record
func (r *AttachmentRepository) Create(ctx context.Context, tenantID int, in AttachmentInput) (*ent.Attachment, error) {
	// Start building a new row
	created, err := r.client.Attachment.Create().

		// Set tenant ID
		SetTenantID(tenantID).

		// Set task ID
		SetTaskID(in.TaskID).

		// Set uploaded by ID
		SetUploadedByID(in.UploadedByID).

		// Set original name
		SetOriginalName(in.OriginalName).

		// Set stored name
		SetStoredName(in.StoredName).

		// Set content type
		SetContentType(in.ContentType).

		// Set size bytes
		SetSizeBytes(in.SizeBytes).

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
func (r *AttachmentRepository) Delete(ctx context.Context, tenantID, id int) (int, error) {
	// Return the result
	return r.client.Attachment.Delete().Where(attachment.ID(id), attachment.TenantID(tenantID)).Exec(ctx)
}
