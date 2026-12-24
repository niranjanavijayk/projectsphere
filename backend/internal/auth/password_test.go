// TEST: checks password rules

package auth

import "testing"

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := HashPassword("StrongPass123!")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if err := CheckPassword("StrongPass123!", hash); err != nil {
		t.Fatalf("CheckPassword() error = %v", err)
	}
	if err := CheckPassword("wrong-password", hash); err == nil {
		t.Fatal("CheckPassword() accepted wrong password")
	}
}
