package repository

import (
	"context"

	"projectsphere/ent"
	"projectsphere/ent/attachment"
)

type AttachmentRepository struct {
	client *ent.Client
}

func NewAttachmentRepository(client *ent.Client) *AttachmentRepository {
	return &AttachmentRepository{client: client}
}

type AttachmentInput struct {
	TaskID       int
	UploadedByID int
	OriginalName string
	StoredName   string
	ContentType  string
	SizeBytes    int64
}

// ListByTask returns the files of one task (newest first) with the uploader loaded.
func (r *AttachmentRepository) ListByTask(ctx context.Context, tenantID, taskID int, o ListOptions) ([]*ent.Attachment, int, error) {
	q := r.client.Attachment.Query().Where(attachment.TenantID(tenantID), attachment.TaskID(taskID))
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := q.WithUploadedBy().
		Order(ent.Desc(attachment.FieldCreatedAt), ent.Desc(attachment.FieldID)).
		Limit(o.Limit).
		Offset(o.Offset).
		All(ctx)
	return items, total, err
}

func (r *AttachmentRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.Attachment, error) {
	return r.client.Attachment.Query().
		Where(attachment.ID(id), attachment.TenantID(tenantID)).
		WithUploadedBy().
		Only(ctx)
}

func (r *AttachmentRepository) Create(ctx context.Context, tenantID int, in AttachmentInput) (*ent.Attachment, error) {
	created, err := r.client.Attachment.Create().
		SetTenantID(tenantID).
		SetTaskID(in.TaskID).
		SetUploadedByID(in.UploadedByID).
		SetOriginalName(in.OriginalName).
		SetStoredName(in.StoredName).
		SetContentType(in.ContentType).
		SetSizeBytes(in.SizeBytes).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.GetInTenant(ctx, tenantID, created.ID)
}

func (r *AttachmentRepository) Delete(ctx context.Context, tenantID, id int) (int, error) {
	return r.client.Attachment.Delete().Where(attachment.ID(id), attachment.TenantID(tenantID)).Exec(ctx)
}
