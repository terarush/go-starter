package middleware

import (
	"context"
	"strings"

	"go-starter/internal/pkg/database"
	"go-starter/internal/pkg/utils"

	"github.com/labstack/echo/v5"
)

// PermissionValidator is an optional hook to override or mock permission checking in tests.
var PermissionValidator func(ctx context.Context, roleID, menuKey string) bool

var (
	ErrForbiddenPermission = utils.NewAppError("AUTH_FORBIDDEN_PERMISSION", "You do not have permission to access this resource")
	ErrRoleInvalid         = utils.NewAppError("AUTH_ROLE_INVALID", "User does not have a valid role")
	ErrDbUnavailable       = utils.NewAppError("SERVICE_UNAVAILABLE", "Authorization database service is unavailable")
)

// RequirePermission enforces that the authenticated user either:
// 1. Is a Super Admin (is_admin == true or role == "admin" / "super_admin" / "Super Admin"), OR
// 2. Has a role assigned that possesses the specified menuKey permission in role_permissions table.
func RequirePermission(menuKey string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			// If user is already authenticated in context (e.g. in unit test or upstream middleware)
			claims, _ := c.Get("user").(map[string]interface{})
			if claims == nil {
				if m, ok := c.Get("user").(map[string]any); ok {
					claims = m
				}
			}

			if claims == nil {
				ok, err := authenticate(c)
				if !ok || err != nil {
					return err
				}
				claims, _ = c.Get("user").(map[string]interface{})
			}

			isAdmin := false
			if val, ok := claims["is_admin"].(bool); ok && val {
				isAdmin = true
			} else if valStr, ok := claims["is_admin"].(string); ok && (valStr == "true" || valStr == "1") {
				isAdmin = true
			}
			role, _ := claims["role"].(string)
			if strings.EqualFold(role, "admin") || strings.EqualFold(role, "super_admin") || strings.EqualFold(role, "Super Admin") {
				isAdmin = true
			}

			// Super Admin bypasses all menu permission checks
			if isAdmin {
				return next(c)
			}

			// Check granular role permissions
			roleID, _ := claims["role_id"].(string)
			userID, _ := claims["user_id"].(string)

			ctx := c.Request().Context()

			if PermissionValidator != nil {
				if PermissionValidator(ctx, roleID, menuKey) {
					return next(c)
				}
				return (&utils.Response{}).ForbiddenResponse(c, ErrForbiddenPermission)
			}

			if database.DB == nil {
				return (&utils.Response{}).ForbiddenResponse(c, ErrDbUnavailable)
			}

			rolesTable := database.T("roles")
			rolePermsTable := database.T("role_permissions")
			usersTable := database.T("users")

			// If role_id is empty in token claims, query users table
			if roleID == "" && userID != "" {
				var dbRoleID *string
				_ = database.DB.WithContext(ctx).Table(usersTable).Select("role_id").Where("id = ?", userID).Take(&dbRoleID)
				if dbRoleID != nil && *dbRoleID != "" {
					roleID = *dbRoleID
				}
			}

			// If user has no custom role, fallback to default "User" role
			if roleID == "" {
				var defaultRole struct{ ID string }
				if err := database.DB.WithContext(ctx).Table(rolesTable).Select("id").Where("name = ?", "User").Take(&defaultRole).Error; err == nil && defaultRole.ID != "" {
					roleID = defaultRole.ID
				}
			}

			if roleID == "" {
				return (&utils.Response{}).ForbiddenResponse(c, ErrRoleInvalid)
			}

			var count int64
			err := database.DB.WithContext(ctx).
				Table(rolePermsTable).
				Where("role_id = ? AND menu_key = ?", roleID, menuKey).
				Count(&count).Error

			if err != nil || count == 0 {
				return (&utils.Response{}).ForbiddenResponse(c, ErrForbiddenPermission)
			}

			return next(c)
		}
	}
}
