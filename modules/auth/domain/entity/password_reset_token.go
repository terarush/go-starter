package entity

import (
	"time"

	"go-starter/internal/pkg/database"
	"go-starter/internal/pkg/utils"
	"gorm.io/gorm"
)

// PasswordResetToken represents a password reset token.
type PasswordResetToken struct {
	ID         string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Email      string     `gorm:"index;not null" json:"email"`
	Token      string     `gorm:"uniqueIndex;not null" json:"-"`
	ExpiresAt  time.Time  `json:"expires_at"`
	UsedAt     *time.Time `json:"used_at,omitempty"`
	LastSentAt time.Time  `gorm:"not null" json:"last_sent_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (t *PasswordResetToken) BeforeCreate(_ *gorm.DB) error {
	if t.ID == "" {
		t.ID = utils.NewUUIDv7()
	}
	now := time.Now()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	if t.LastSentAt.IsZero() {
		t.LastSentAt = now
	}
	return nil
}

func (*PasswordResetToken) TableName() string {
	return database.T("password_reset_tokens")
}
