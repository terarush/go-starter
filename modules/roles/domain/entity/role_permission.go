package entity

import (
	"time"

	"go-starter/internal/pkg/database"
	"go-starter/internal/pkg/utils"
	"gorm.io/gorm"
)

type RolePermission struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	RoleID    string    `gorm:"type:varchar(36);not null;index;uniqueIndex:idx_role_menu" json:"role_id"`
	MenuKey   string    `gorm:"type:varchar(100);not null;index;uniqueIndex:idx_role_menu" json:"menu_key"`
	CreatedAt time.Time `json:"created_at"`
}

func (p *RolePermission) BeforeCreate(_ *gorm.DB) error {
	if p.ID == "" {
		p.ID = utils.NewUUIDv7()
	}
	return nil
}

func (*RolePermission) TableName() string {
	return database.T("role_permissions")
}
