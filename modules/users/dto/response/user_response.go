package response

import (
	"time"

	"go-starter/internal/pkg/database"
	"go-starter/modules/users/domain/entity"
)

// UserResponse represents a user response
type UserResponse struct {
	ID           string                     `json:"id"`
	FirstName    string                     `json:"first_name"`
	LastName     string                     `json:"last_name"`
	Username     string                     `json:"username"`
	Email        string                     `json:"email"`
	Role         string                     `json:"role"`
	IsAdmin      bool                       `json:"is_admin"`
	RoleID       *string                    `json:"role_id,omitempty"`
	RoleName     string                     `json:"role_name,omitempty"`
	Permissions  []string                   `json:"permissions,omitempty"`
	Avatar       string                     `json:"avatar"`
	Banner       string                     `json:"banner"`
	Bio          string                     `json:"bio"`
	Location     string                     `json:"location"`
	Website      string                     `json:"website"`
	AuthProvider string                     `json:"auth_provider"`
	Links        []entity.UserProfileLink   `json:"links,omitempty"`
	Socials      []entity.UserSocialMedia   `json:"socials,omitempty"`
	Badges       []entity.UserBadge         `json:"badges,omitempty"`
	Sections     []entity.UserCustomSection `json:"sections,omitempty"`
	CreatedAt    time.Time                  `json:"created_at"`
	UpdatedAt    time.Time                  `json:"updated_at"`
}

// FromEntity converts a user entity to a user response
func FromEntity(user *entity.User) *UserResponse {
	isAdmin := user.IsAdmin
	roleName := "User"
	var permissions []string

	if len(user.Permissions) > 0 {
		permissions = user.Permissions
	}

	if isAdmin {
		roleName = "Super Admin"
	} else {
		if user.RoleName != "" {
			roleName = user.RoleName
		}
		if len(permissions) == 0 && database.DB != nil {
			rolesTable := database.T("roles")
			rolePermsTable := database.T("role_permissions")

			var roleID string
			if user.RoleID != nil && *user.RoleID != "" {
				roleID = *user.RoleID
			}

			if roleID == "" {
				var defaultRole struct {
					ID   string
					Name string
				}
				if err := database.DB.Table(rolesTable).Select("id, name").Where("name = ?", "User").Take(&defaultRole).Error; err == nil && defaultRole.ID != "" {
					roleID = defaultRole.ID
					user.RoleID = &defaultRole.ID
					roleName = defaultRole.Name
				}
			} else if roleName == "User" {
				var foundRole struct {
					Name string
				}
				if err := database.DB.Table(rolesTable).Select("name").Where("id = ?", roleID).Take(&foundRole).Error; err == nil && foundRole.Name != "" {
					roleName = foundRole.Name
				}
			}

			if roleID != "" {
				var perms []string
				database.DB.Table(rolePermsTable).Where("role_id = ?", roleID).Pluck("menu_key", &perms)
				permissions = perms
			}
		}

		if len(permissions) == 0 {
			permissions = []string{"workspace.dashboard", "settings.profile"}
		}
	}

	return &UserResponse{
		ID:           user.ID,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		Username:     user.Username,
		Email:        user.Email,
		Role:         roleName,
		IsAdmin:      isAdmin,
		RoleID:       user.RoleID,
		RoleName:     roleName,
		Permissions:  permissions,
		Avatar:       user.Avatar,
		Banner:       user.Banner,
		Bio:          user.Bio,
		Location:     user.Location,
		Website:      user.Website,
		AuthProvider: user.AuthProvider,
		Links:        user.Links,
		Socials:      user.Socials,
		Badges:       user.Badges,
		Sections:     user.Sections,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
}

// FromEntities converts a slice of user entities to a slice of user responses
func FromEntities(users []*entity.User) []*UserResponse {
	responses := make([]*UserResponse, len(users))
	for i, user := range users {
		responses[i] = FromEntity(user)
	}
	return responses
}
