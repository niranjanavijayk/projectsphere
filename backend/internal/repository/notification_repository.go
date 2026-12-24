package repository // Part of the "repository" package

// Imports
import (
	"context"

	// Imports
	"projectsphere/ent"
	"projectsphere/ent/notification"
	"projectsphere/ent/predicate"
)

// Data shape: notification repository
type NotificationRepository struct {
	client *ent.Client
}

// Create a new notification repository
func NewNotificationRepository(client *ent.Client) *NotificationRepository {
	// Return the result
	return &NotificationRepository{client: client}
}

// Data shape: notification input
type NotificationInput struct {
	UserID     int    // Field: user ID
	Type       string // Field: type
	Message    string // Field: message
	EntityType string // Field: entity type
	EntityID   *int   // Field: entity ID
}

// REPOSITORY: Add a new record
func (r *NotificationRepository) Create(ctx context.Context, tenantID int, in NotificationInput) error {
	// Start building a new row
	_, err := r.client.Notification.Create().

		// Set tenant ID
		SetTenantID(tenantID).

		// Set user ID
		SetUserID(in.UserID).

		// Set type
		SetType(in.Type).

		// Set message
		SetMessage(in.Message).

		// Set entity type
		SetEntityType(in.EntityType).

		// Set nillable entity ID
		SetNillableEntityID(in.EntityID).

		// Save to the database
		Save(ctx)
	return err // Return the error to the caller
}

// Mine
func mine(tenantID, userID int) []predicate.Notification {
	// Return the result
	return []predicate.Notification{notification.TenantID(tenantID), notification.UserID(userID)}
}

// ListForUser returns only the caller's own notifications, newest first.
func (r *NotificationRepository) ListForUser(ctx context.Context, tenantID, userID int, unreadOnly bool, o ListOptions) ([]*ent.Notification, int, error) {
	// Preds comes from mine
	preds := mine(tenantID, userID)

	// Check the condition
	if unreadOnly {
		// Preds comes from append
		preds = append(preds, notification.IsRead(false))
	}

	// Start a database query
	total, err := r.client.Notification.Query().Where(preds...).Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Start a database query
	items, err := r.client.Notification.Query().

		// Filter the rows (WHERE)
		Where(preds...).

		// Sort the rows
		Order(ent.Desc(notification.FieldCreatedAt), ent.Desc(notification.FieldID)).

		// How many rows
		Limit(o.Limit).

		// How many to skip
		Offset(o.Offset).

		// Run it and get all rows
		All(ctx)

	// Return the result
	return items, total, err
}

// Count unread
func (r *NotificationRepository) CountUnread(ctx context.Context, tenantID, userID int) (int, error) {
	// Preds comes from append
	preds := append(mine(tenantID, userID), notification.IsRead(false))

	// Return the result
	return r.client.Notification.Query().Where(preds...).Count(ctx)
}

// MarkRead returns how many rows changed (0 = not yours or not found).
func (r *NotificationRepository) MarkRead(ctx context.Context, tenantID, userID, id int) (int, error) {
	// Preds comes from append
	preds := append(mine(tenantID, userID), notification.ID(id))

	// Return the result
	return r.client.Notification.Update().Where(preds...).SetIsRead(true).Save(ctx)
}

// REPOSITORY: Mark all as read
func (r *NotificationRepository) MarkAllRead(ctx context.Context, tenantID, userID int) (int, error) {
	// Preds comes from append
	preds := append(mine(tenantID, userID), notification.IsRead(false))

	// Return the result
	return r.client.Notification.Update().Where(preds...).SetIsRead(true).Save(ctx)
}
