package utils

import (
	"fmt"

	"github.com/google/uuid"
)

// NewUUIDv7 generates a time-ordered UUID v7 string (RFC 9562).
func NewUUIDv7() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return id.String()
}

// IsValidUUID reports whether s is a valid UUID string.
func IsValidUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

// ClaimString extracts a string claim (such as user_id) from JWT claims,
// gracefully converting legacy numeric claims if present.
func ClaimString(claims map[string]any, key string) string {
	if claims == nil {
		return ""
	}
	switch v := claims[key].(type) {
	case string:
		return v
	case float64:
		if v == 0 {
			return ""
		}
		return fmt.Sprintf("%.0f", v)
	default:
		return ""
	}
}
