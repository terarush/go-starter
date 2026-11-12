package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestRequirePermission_SuperAdminBypass(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// Mock claims with is_admin: true
	c.Set("user", map[string]interface{}{
		"user_id":  "test-user",
		"is_admin": true,
	})

	mw := RequirePermission("any.permission")(func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	if err := mw(c); err != nil {
		t.Fatalf("unexpected error for super admin bypass: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got: %d", rec.Code)
	}
}

func TestRequirePermission_CustomValidator(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	c.Set("user", map[string]interface{}{
		"user_id":  "user-1",
		"role_id":  "role-member",
		"is_admin": false,
	})

	PermissionValidator = func(ctx context.Context, roleID, menuKey string) bool {
		return roleID == "role-member" && menuKey == "workspace.dashboard"
	}
	defer func() { PermissionValidator = nil }()

	// Valid permission
	mw := RequirePermission("workspace.dashboard")(func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	if err := mw(c); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for allowed permission, got: %d", rec.Code)
	}

	// Invalid permission
	recDenied := httptest.NewRecorder()
	cDenied := e.NewContext(req, recDenied)
	cDenied.Set("user", map[string]interface{}{
		"user_id":  "user-1",
		"role_id":  "role-member",
		"is_admin": false,
	})
	mwDenied := RequirePermission("admin.settings")(func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	_ = mwDenied(cDenied)
	if recDenied.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for missing permission, got: %d", recDenied.Code)
	}
}
