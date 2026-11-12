package middleware

import (
	"context"
	"fmt"
	"strings"

	"go-starter/internal/pkg/jwt"
	"go-starter/internal/pkg/utils"

	"github.com/labstack/echo/v5"
)

var (
	jwtService       jwt.JWT
	sessionValidator func(ctx context.Context, sessionID string) bool
)

var (
	ErrTokenRequired       = utils.NewAppError("AUTH_TOKEN_REQUIRED", "Authorization header is required")
	ErrTokenInvalid        = utils.NewAppError("AUTH_TOKEN_INVALID", "Invalid or malformed authorization token")
	ErrSessionRevoked      = utils.NewAppError("AUTH_SESSION_REVOKED", "Device session has expired or been revoked")
	ErrForbiddenRole       = utils.NewAppError("AUTH_FORBIDDEN_ROLE", "You do not have access to this resource")
	ErrForbiddenAdmin      = utils.NewAppError("AUTH_FORBIDDEN_ADMIN", "Only administrators are authorized to access this resource")
	ErrForbiddenSuperAdmin = utils.NewAppError("AUTH_FORBIDDEN_SUPER_ADMIN", "Only super administrators are authorized to access this resource")
)

// Role constants — single source of truth for role strings used in JWT claims
// and RequireRole gates.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

func InitializeAuth(service jwt.JWT) {
	jwtService = service
}

// SetSessionValidator registers an optional callback that checks whether a JWT's
// "sid" (device session ID) is still active.
func SetSessionValidator(fn func(ctx context.Context, sessionID string) bool) {
	sessionValidator = fn
}

// authenticate validates the Bearer token and stores its claims in context,
// returning (true, nil) on success or (false, err) after writing a 401 response.
// Shared by Auth, RequireRole, and RequirePermission.
func authenticate(c *echo.Context) (bool, error) {
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return false, (&utils.Response{}).UnauthorizedResponse(c, ErrTokenRequired)
	}

	if !strings.HasPrefix(authHeader, "Bearer ") {
		return false, (&utils.Response{}).UnauthorizedResponse(c, ErrTokenInvalid)
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")

	claims, err := jwtService.ParseToken(token)
	if err != nil {
		return false, (&utils.Response{}).UnauthorizedResponse(c, utils.NewAppError("AUTH_TOKEN_INVALID", fmt.Sprintf("Invalid token: %v", err)))
	}

	if sid, ok := claims["sid"].(string); ok && sid != "" && sessionValidator != nil {
		if !sessionValidator(c.Request().Context(), sid) {
			return false, (&utils.Response{}).UnauthorizedResponse(c, ErrSessionRevoked)
		}
	}

	c.Set("user", claims)
	c.Set("access_token", token)

	return true, nil
}

func Auth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		ok, err := authenticate(c)
		if !ok || err != nil {
			return err
		}

		return next(c)
	}
}

// RequireRole authenticates the request and enforces that the token's role claim equals role.
func RequireRole(role string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			ok, err := authenticate(c)
			if !ok || err != nil {
				return err
			}

			claims, _ := c.Get("user").(map[string]interface{})
			if claims["role"] != role {
				return (&utils.Response{}).ForbiddenResponse(c, ErrForbiddenRole)
			}

			return next(c)
		}
	}
}

var RequireAdmin = echo.MiddlewareFunc(func(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		ok, err := authenticate(c)
		if !ok || err != nil {
			return err
		}

		claims, _ := c.Get("user").(map[string]interface{})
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

		if !isAdmin {
			return (&utils.Response{}).ForbiddenResponse(c, ErrForbiddenAdmin)
		}

		return next(c)
	}
})

// RequireSuperAdmin authenticates the request and enforces that the token represents a super admin
// (is_admin == true or role == "admin" / "super_admin" / "Super Admin").
var RequireSuperAdmin = echo.MiddlewareFunc(func(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		ok, err := authenticate(c)
		if !ok || err != nil {
			return err
		}

		claims, _ := c.Get("user").(map[string]interface{})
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

		if !isAdmin {
			return (&utils.Response{}).ForbiddenResponse(c, ErrForbiddenSuperAdmin)
		}

		return next(c)
	}
})
