// TEST: checks login tokens

package auth

import (
	"testing"
	"time"

	entuser "projectsphere/ent/user"
)

func TestTokenRoundTrip(t *testing.T) {
	tenantID := 7
	raw, err := NewToken("test-secret", 42, entuser.RoleOrgAdmin, &tenantID, time.Hour)
	if err != nil {
		t.Fatalf("NewToken() error = %v", err)
	}

	claims, err := ParseToken("test-secret", raw)
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if claims.UserID != 42 || claims.Role != entuser.RoleOrgAdmin || claims.TenantID == nil || *claims.TenantID != 7 {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestTokenRejectsWrongSecret(t *testing.T) {
	raw, err := NewToken("secret-a", 42, entuser.RoleTeamMember, nil, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseToken("secret-b", raw); err == nil {
		t.Fatal("ParseToken() accepted token signed by wrong secret")
	}
}
