package service

import "testing"

func TestGetMenuRegistry(t *testing.T) {
	registry := GetMenuRegistry()
	if len(registry) == 0 {
		t.Fatal("expected non-empty menu registry")
	}

	expectedKeys := []string{"workspace.dashboard", "users.management", "roles.management", "settings.profile"}
	for _, key := range expectedKeys {
		if !IsValidMenuKey(key) {
			t.Fatalf("expected menu key %s to be valid", key)
		}
	}

	if IsValidMenuKey("non_existent_key") {
		t.Fatal("expected invalid menu key to return false")
	}
}
