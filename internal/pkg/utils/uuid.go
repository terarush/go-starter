package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"time"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// NewUUIDv7 generates a time-ordered UUIDv7 according to RFC 9562.
// Layout:
//   unix_ts_ms (48 bits) | ver (4 bits = 7) | rand_a (12 bits) | var (2 bits = 2) | rand_b (62 bits)
func NewUUIDv7() string {
	var value [16]byte
	now := time.Now().UnixMilli()

	// 48-bit timestamp
	value[0] = byte(now >> 40)
	value[1] = byte(now >> 32)
	value[2] = byte(now >> 24)
	value[3] = byte(now >> 16)
	value[4] = byte(now >> 8)
	value[5] = byte(now)

	// Random bytes
	if _, err := rand.Read(value[6:]); err != nil {
		panic(fmt.Sprintf("crypto/rand failed: %v", err))
	}

	// Version 7: set bits 4-7 of byte 6 to 0111 (0x70)
	value[6] = (value[6] & 0x0f) | 0x70

	// Variant 1 (RFC 4122/9562): set bits 6-7 of byte 8 to 10 (0x80)
	value[8] = (value[8] & 0x3f) | 0x80

	buf := make([]byte, 36)
	hex.Encode(buf[0:8], value[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], value[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], value[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], value[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], value[10:16])

	return string(buf)
}

// IsValidUUID checks if the given string is a valid 36-character hyphenated UUID.
func IsValidUUID(id string) bool {
	return uuidRegex.MatchString(id)
}
