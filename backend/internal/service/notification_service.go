package service // Part of the "service" package

// Imports
import (
	"context"
	"log/slog"

	// Imports
	"projectsphere/ent"
	"projectsphere/internal/repository"
)

// Data shape: notification service
type NotificationService struct {
	notes *repository.NotificationRepository
}

// Create a new notification service
func NewNotificationService(notes *repository.NotificationRepository) *NotificationService {
	// Return the result
	return &NotificationService{notes: notes}
}

const maxNotificationMessage = 500

// Shorten
func shorten(text string, max int) string {
	// Keep a value in r
	r := []rune(text)

	// Check the condition
	if len(r) <= max {
		return text // Return the result
	}

	// Return the result
	return string(r[:max-1]) + "…"
}

// Notify sends an in-app message to ONE user of the actor's tenant.
// - nobody is notified about their own action
// - a failure is only logged (it must not break the real request)
// - nil-safe, like AuditService
// In-app notification; you are not notified about your own action
func (s *NotificationService) Notify(ctx context.Context, a Actor, toUserID int, typ, message, entityType string, entityID int) {
	// Check the condition
	if s == nil || toUserID <= 0 || toUserID == a.UserID {
		// Stop here
		return
	}

	// Err comes from create
	err := s.notes.Create(ctx, a.TenantID, repository.NotificationInput{
		UserID:     toUserID,                                 // Fill in user ID
		Type:       typ,                                      // Fill in type
		Message:    shorten(message, maxNotificationMessage), // Fill in message
		EntityType: entityType,                               // Fill in entity type
		EntityID:   idPtr(entityID),                          // Fill in entity ID
	})

	// Stop if something failed
	if err != nil {
		slog.Error("notification write failed", "error", err, "type", typ)
	}
}

// NotifyMany sends the same message to several users, once each.
func (s *NotificationService) NotifyMany(ctx context.Context, a Actor, toUserIDs []int, typ, message, entityType string, entityID int) {
	// Keep a value in seen
	seen := map[int]bool{}

	// Repeat for each of to user IDs
	for _, id := range toUserIDs {
		// Check the condition
		if seen[id] {
			continue
		}

		// Set seen
		seen[id] = true
		s.Notify(ctx, a, id, typ, message, entityType, entityID)
	}
}

// SERVICE: Get a page of records
func (s *NotificationService) List(ctx context.Context, a Actor, unreadOnly bool, o ListOptions) ([]*ent.Notification, int, error) {
	// Call list for user and get results
	items, total, err := s.notes.ListForUser(ctx, a.TenantID, a.UserID, unreadOnly, o)

	// Return the result
	return items, total, translate(err)
}

// SERVICE: Count unread notifications
func (s *NotificationService) UnreadCount(ctx context.Context, a Actor) (int, error) {
	// Call count unread, get n
	n, err := s.notes.CountUnread(ctx, a.TenantID, a.UserID)

	// Return the result
	return n, translate(err)
}

// MarkRead only works on the caller's own notification. Anything else is "not found".
func (s *NotificationService) MarkRead(ctx context.Context, a Actor, id int) error {
	// Call mark read, get n
	n, err := s.notes.MarkRead(ctx, a.TenantID, a.UserID, id)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if n == 0 {
		// Stop with a "not found" error
		return notFound("notification not found")
	}
	return nil // Finished with no error
}

// SERVICE: Mark all as read
func (s *NotificationService) MarkAllRead(ctx context.Context, a Actor) (int, error) {
	// Call mark all read, get n
	n, err := s.notes.MarkAllRead(ctx, a.TenantID, a.UserID)

	// Return the result
	return n, translate(err)
}
