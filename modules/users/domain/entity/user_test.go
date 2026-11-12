package entity

import (
	"testing"

	"go-starter/internal/pkg/utils"
)

func TestUserBeforeCreate(t *testing.T) {
	u := NewUser("Test", "User", "testuser", "test@example.com", "secret")
	if !utils.IsValidUUID(u.ID) {
		t.Fatalf("expected NewUser to generate valid UUIDv7 ID, got: %s", u.ID)
	}

	u2 := &User{FirstName: "NoID"}
	if err := u2.BeforeCreate(nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !utils.IsValidUUID(u2.ID) {
		t.Fatalf("expected BeforeCreate to populate UUIDv7, got: %s", u2.ID)
	}
}
