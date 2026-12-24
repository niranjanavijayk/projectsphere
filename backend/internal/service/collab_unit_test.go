// TEST: checks notification helpers

package service

import (
	"context"
	"strings"
	"testing"
)

// A nil audit/notification service must be harmless: small tests can build
// services without them and nothing may panic.
func TestNilCollabServicesAreSafe(t *testing.T) {
	ctx := context.Background()
	a := Actor{UserID: 1, TenantID: 1}

	var audit *AuditService
	audit.Record(ctx, a, "x.y", "x", 1, nil)
	audit.RecordPlatform(ctx, 1, "x.y", "x", 1, nil)

	var notes *NotificationService
	notes.Notify(ctx, a, 2, "t", "message", "task", 1)
	notes.NotifyMany(ctx, a, []int{2, 3, 2}, "t", "message", "task", 1)
}

func TestShorten(t *testing.T) {
	if got := shorten("short", 10); got != "short" {
		t.Errorf("shorten(short) = %q", got)
	}
	long := strings.Repeat("é", 20)
	got := shorten(long, 5)
	if r := []rune(got); len(r) != 5 || r[4] != '…' {
		t.Errorf("shorten(long, 5) = %q, want 5 runes ending with an ellipsis", got)
	}
}

func TestIDPtr(t *testing.T) {
	if idPtr(0) != nil || idPtr(-3) != nil {
		t.Error("idPtr must return nil for ids <= 0")
	}
	if p := idPtr(7); p == nil || *p != 7 {
		t.Error("idPtr(7) must point to 7")
	}
}
