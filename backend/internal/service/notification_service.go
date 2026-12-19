package service

import (
	"context"
	"log/slog"

	"projectsphere/ent"
	"projectsphere/internal/repository"
)

type NotificationService struct {
	notes *repository.NotificationRepository
}

func NewNotificationService(notes *repository.NotificationRepository) *NotificationService {
	return &NotificationService{notes: notes}
}

const maxNotificationMessage = 500

func shorten(text string, max int) string {
	r := []rune(text)
	if len(r) <= max {
		return text
	}
	return string(r[:max-1]) + "…"
}

// Notify sends an in-app message to ONE user of the actor's tenant.
// - nobody is notified about their own action
// - a failure is only logged (it must not break the real request)
// - nil-safe, like AuditService
func (s *NotificationService) Notify(ctx context.Context, a Actor, toUserID int, typ, message, entityType string, entityID int) {
	if s == nil || toUserID <= 0 || toUserID == a.UserID {
		return
	}
	err := s.notes.Create(ctx, a.TenantID, repository.NotificationInput{
		UserID:     toUserID,
		Type:       typ,
		Message:    shorten(message, maxNotificationMessage),
		EntityType: entityType,
		EntityID:   idPtr(entityID),
	})
	if err != nil {
		slog.Error("notification write failed", "error", err, "type", typ)
	}
}

// NotifyMany sends the same message to several users, once each.
func (s *NotificationService) NotifyMany(ctx context.Context, a Actor, toUserIDs []int, typ, message, entityType string, entityID int) {
	seen := map[int]bool{}
	for _, id := range toUserIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		s.Notify(ctx, a, id, typ, message, entityType, entityID)
	}
}

func (s *NotificationService) List(ctx context.Context, a Actor, unreadOnly bool, o ListOptions) ([]*ent.Notification, int, error) {
	items, total, err := s.notes.ListForUser(ctx, a.TenantID, a.UserID, unreadOnly, o)
	return items, total, translate(err)
}

func (s *NotificationService) UnreadCount(ctx context.Context, a Actor) (int, error) {
	n, err := s.notes.CountUnread(ctx, a.TenantID, a.UserID)
	return n, translate(err)
}

// MarkRead only works on the caller's own notification. Anything else is "not found".
func (s *NotificationService) MarkRead(ctx context.Context, a Actor, id int) error {
	n, err := s.notes.MarkRead(ctx, a.TenantID, a.UserID, id)
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return notFound("notification not found")
	}
	return nil
}

func (s *NotificationService) MarkAllRead(ctx context.Context, a Actor) (int, error) {
	n, err := s.notes.MarkAllRead(ctx, a.TenantID, a.UserID)
	return n, translate(err)
}
