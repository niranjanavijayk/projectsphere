package repository

import (
	"context"

	"projectsphere/ent"
	"projectsphere/ent/notification"
	"projectsphere/ent/predicate"
)

type NotificationRepository struct {
	client *ent.Client
}

func NewNotificationRepository(client *ent.Client) *NotificationRepository {
	return &NotificationRepository{client: client}
}

type NotificationInput struct {
	UserID     int
	Type       string
	Message    string
	EntityType string
	EntityID   *int
}

func (r *NotificationRepository) Create(ctx context.Context, tenantID int, in NotificationInput) error {
	_, err := r.client.Notification.Create().
		SetTenantID(tenantID).
		SetUserID(in.UserID).
		SetType(in.Type).
		SetMessage(in.Message).
		SetEntityType(in.EntityType).
		SetNillableEntityID(in.EntityID).
		Save(ctx)
	return err
}

func mine(tenantID, userID int) []predicate.Notification {
	return []predicate.Notification{notification.TenantID(tenantID), notification.UserID(userID)}
}

// ListForUser returns only the caller's own notifications, newest first.
func (r *NotificationRepository) ListForUser(ctx context.Context, tenantID, userID int, unreadOnly bool, o ListOptions) ([]*ent.Notification, int, error) {
	preds := mine(tenantID, userID)
	if unreadOnly {
		preds = append(preds, notification.IsRead(false))
	}
	total, err := r.client.Notification.Query().Where(preds...).Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := r.client.Notification.Query().
		Where(preds...).
		Order(ent.Desc(notification.FieldCreatedAt), ent.Desc(notification.FieldID)).
		Limit(o.Limit).
		Offset(o.Offset).
		All(ctx)
	return items, total, err
}

func (r *NotificationRepository) CountUnread(ctx context.Context, tenantID, userID int) (int, error) {
	preds := append(mine(tenantID, userID), notification.IsRead(false))
	return r.client.Notification.Query().Where(preds...).Count(ctx)
}

// MarkRead returns how many rows changed (0 = not yours or not found).
func (r *NotificationRepository) MarkRead(ctx context.Context, tenantID, userID, id int) (int, error) {
	preds := append(mine(tenantID, userID), notification.ID(id))
	return r.client.Notification.Update().Where(preds...).SetIsRead(true).Save(ctx)
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context, tenantID, userID int) (int, error) {
	preds := append(mine(tenantID, userID), notification.IsRead(false))
	return r.client.Notification.Update().Where(preds...).SetIsRead(true).Save(ctx)
}
