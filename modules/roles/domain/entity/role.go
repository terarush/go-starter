package entity

import (
	"time"

	"go-starter/internal/pkg/database"
	"go-starter/internal/pkg/utils"
	"gorm.io/gorm"
)

type Role struct {
	ID          string           `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name        string           `gorm:"type:varchar(50);not null;uniqueIndex" json:"name"`
	Description string           `gorm:"type:varchar(255)" json:"description"`
	IsSystem    bool             `gorm:"default:false" json:"is_system"`
	Permissions []RolePermission `gorm:"foreignKey:RoleID;constraint:OnDelete:CASCADE" json:"permissions,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

func (r *Role) BeforeCreate(_ *gorm.DB) error {
	if r.ID == "" {
		r.ID = utils.NewUUIDv7()
	}
	return nil
}

func (*Role) TableName() string {
	return database.T("roles")
}
