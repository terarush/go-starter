package entity

import (
	"time"

	"go-starter/internal/pkg/database"
	"go-starter/internal/pkg/utils"
	"gorm.io/gorm"
)

// UserProfileLink represents custom links/social links associated with a user profile
type UserProfileLink struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string    `gorm:"type:varchar(36);not null;index" json:"user_id"`
	Title     string    `gorm:"type:varchar(100);not null" json:"title"`
	URL       string    `gorm:"type:varchar(255);not null" json:"url"`
	Icon      string    `gorm:"type:varchar(50)" json:"icon"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (l *UserProfileLink) BeforeCreate(_ *gorm.DB) error {
	if l.ID == "" {
		l.ID = utils.NewUUIDv7()
	}
	return nil
}

// TableName specifies the table name for UserProfileLink
func (*UserProfileLink) TableName() string {
	return database.T("user_profile_links")
}

// UserSocialMedia stores social media account handles
type UserSocialMedia struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string    `gorm:"type:varchar(36);not null;index" json:"user_id"`
	Platform  string    `gorm:"type:varchar(50);not null" json:"platform"` // instagram, youtube, twitter/x, tiktok, linkedin, github
	Handle    string    `gorm:"type:varchar(100);not null" json:"handle"`
	URL       string    `gorm:"type:varchar(255)" json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *UserSocialMedia) BeforeCreate(_ *gorm.DB) error {
	if s.ID == "" {
		s.ID = utils.NewUUIDv7()
	}
	return nil
}

func (*UserSocialMedia) TableName() string {
	return database.T("user_social_medias")
}

// UserBadge stores achievements or verified badges for creator
type UserBadge struct {
	ID          string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID      string    `gorm:"type:varchar(36);not null;index" json:"user_id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"` // Top Seller, Verified Creator, Early Supporter
	Icon        string    `gorm:"type:varchar(100)" json:"icon"`
	Description string    `gorm:"type:varchar(255)" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (b *UserBadge) BeforeCreate(_ *gorm.DB) error {
	if b.ID == "" {
		b.ID = utils.NewUUIDv7()
	}
	return nil
}

func (*UserBadge) TableName() string {
	return database.T("user_badges")
}

// UserCustomSection allows creators to add pinned text/FAQS/featured content sections to their profile
type UserCustomSection struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string    `gorm:"type:varchar(36);not null;index" json:"user_id"`
	Title     string    `gorm:"type:varchar(150);not null" json:"title"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *UserCustomSection) BeforeCreate(_ *gorm.DB) error {
	if s.ID == "" {
		s.ID = utils.NewUUIDv7()
	}
	return nil
}

func (*UserCustomSection) TableName() string {
	return database.T("user_custom_sections")
}

// User represents a user entity
type User struct {
	ID                    string              `gorm:"primaryKey;type:varchar(36)" json:"id"`
	FirstName             string              `json:"first_name"`
	LastName              string              `json:"last_name"`
	Username              string              `json:"username" gorm:"type:varchar(50)"`
	Email                 string              `json:"email"`
	Role                  string              `json:"role" gorm:"type:varchar(20);default:user"`
	IsAdmin               bool                `json:"is_admin" gorm:"default:false;index"`
	RoleID                *string             `json:"role_id,omitempty" gorm:"type:varchar(36);index"`
	RoleName              string              `json:"role_name,omitempty" gorm:"-"`
	Permissions           []string            `json:"permissions,omitempty" gorm:"-"`
	Avatar                string              `json:"avatar"`
	Banner                string              `json:"banner"`
	Bio                   string              `json:"bio" gorm:"type:text"`
	Location              string              `json:"location" gorm:"type:varchar(100)"`
	Website               string              `json:"website" gorm:"type:varchar(255)"`
	VerifiedAt            *time.Time          `json:"verified_at,omitempty"`
	AuthProvider          string              `json:"auth_provider" gorm:"type:varchar(20);default:local"`
	GoogleID              string              `json:"google_id" gorm:"type:varchar(100)"`
	Password              string              `json:"-"`
	RefreshToken          string              `json:"-" gorm:"type:char(64)"`
	RefreshTokenExpiresAt *time.Time          `json:"-" gorm:"index"`
	Links                 []UserProfileLink   `json:"links,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Socials               []UserSocialMedia   `json:"socials,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Badges                []UserBadge         `json:"badges,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Sections              []UserCustomSection `json:"sections,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	CreatedAt             time.Time           `json:"created_at"`
	UpdatedAt             time.Time           `json:"updated_at"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = utils.NewUUIDv7()
	}
	if u.RoleID == nil && !u.IsAdmin && tx != nil {
		var userRole struct{ ID string }
		rolesTable := database.T("roles")
		if err := tx.Table(rolesTable).Select("id").Where("name = ?", "User").Take(&userRole).Error; err == nil && userRole.ID != "" {
			u.RoleID = &userRole.ID
		}
	}
	return nil
}

// TableName specifies the table name for User
func (*User) TableName() string {
	return database.T("users")
}

// MaxProfileLinks defines the maximum allowed custom links per user profile (max 5)
const MaxProfileLinks = 5

// MaxCustomSections defines the maximum allowed custom sections per user profile (max 3)
const MaxCustomSections = 3

// MaxBadges defines the maximum allowed badges per user profile (max 10)
const MaxBadges = 10

// NewUser creates a new user instance
func NewUser(firstName, lastName, username, email, password string) *User {
	now := time.Now()
	return &User{
		ID:        utils.NewUUIDv7(),
		FirstName: firstName,
		LastName:  lastName,
		Username:  username,
		Email:     email,
		Password:  password,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// NewGoogleUser creates a new user from Google OAuth
func NewGoogleUser(firstName, lastName, email, googleID, avatar string) *User {
	now := time.Now()
	return &User{
		ID:           utils.NewUUIDv7(),
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		GoogleID:     googleID,
		Avatar:       avatar,
		AuthProvider: "google",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}
