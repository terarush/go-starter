package utils

import (
	"regexp"
	"testing"
	"time"
)

func TestNewUUIDv7(t *testing.T) {
	id1 := NewUUIDv7()
	time.Sleep(2 * time.Millisecond)
	id2 := NewUUIDv7()

	if !IsValidUUID(id1) {
		t.Fatalf("expected id1 to be valid UUID, got: %s", id1)
	}
	if !IsValidUUID(id2) {
		t.Fatalf("expected id2 to be valid UUID, got: %s", id2)
	}
	if id1 >= id2 {
		t.Fatalf("expected id1 < id2 for UUIDv7 chronological order, got id1=%s, id2=%s", id1, id2)
	}

	uuidv7Regex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !uuidv7Regex.MatchString(id1) {
		t.Fatalf("id1 does not match UUIDv7 format: %s", id1)
	}
}
