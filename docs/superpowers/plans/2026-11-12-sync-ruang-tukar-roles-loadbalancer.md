# Sync Roles, Multi-Pod Load Balancer, and Core Architecture Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Sync role management and granular RBAC, multi-pod backend load balancing with Nginx, health check node tracking, standalone Docker migration runner, and UUIDv7/security infrastructure from `ruang-tukar` to `go-starter`.

**Architecture:** A multi-stage Docker build compiles both Echo backend (`main`) and migration CLI (`migrate`). The runtime environment runs two isolated backend pods (`app-1` and `app-2`) behind an Nginx reverse proxy with dynamic upstream failover on port 8080. A modular RBAC system (`modules/roles`) manages role permissions with minimal default seeding and `RequirePermission` middleware.

**Tech Stack:** Go 1.25, Echo v5, GORM, PostgreSQL 16, Nginx Alpine, Docker Compose.

## Global Constraints
- Target workspace: `/home/rafii/repos/go-starter`. Reference source: `/home/rafii/repos/ruang-tukar`.
- Go module name: `go-starter` (do not import `ruang-tukar` packages directly; adapt package imports to `go-starter/...`).
- Database schema table naming must preserve `database.T(...)` schema prefixing (`core.<table_name>`).
- Primary keys for users and roles use RFC 9562 UUIDv7 strings (`VARCHAR(36)`).
- All git commits must be made with `--no-gpg-sign` to avoid sandbox GPG errors.

---

### Task 1: Core Utilities (UUIDv7), Security Headers, and Real IP Extractor

**Files:**
- Create: `internal/pkg/utils/uuid.go`
- Create: `internal/pkg/utils/uuid_test.go`
- Create: `internal/pkg/middleware/security.go`
- Create: `internal/pkg/middleware/security_test.go`
- Modify: `internal/app/app.go`

**Interfaces:**
- Consumes: Standard Go crypto/rand, time, Echo v5.
- Produces:
  - `utils.NewUUIDv7() string`
  - `utils.IsValidUUID(id string) bool`
  - `middleware.SecurityHeaders(next echo.HandlerFunc) echo.HandlerFunc`
  - `app.SetRouter() *echo.Echo` with `IPExtractor` set.

- [ ] **Step 1: Write the failing tests for UUIDv7 and Security Headers**

Write `internal/pkg/utils/uuid_test.go`:
```go
package utils

import (
	"regexp"
	"testing"
	"time"
)

func TestNewUUIDv7(t *testing.T) {
	id1 := NewUUIDv7()
	time.Sleep(2 * time.Millisecond)
	id2 := NewUUIDv7()

	if !IsValidUUID(id1) {
		t.Fatalf("expected id1 to be valid UUID, got: %s", id1)
	}
	if !IsValidUUID(id2) {
		t.Fatalf("expected id2 to be valid UUID, got: %s", id2)
	}
	if id1 >= id2 {
		t.Fatalf("expected id1 < id2 for UUIDv7 chronological order, got id1=%s, id2=%s", id1, id2)
	}

	uuidv7Regex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !uuidv7Regex.MatchString(id1) {
		t.Fatalf("id1 does not match UUIDv7 format: %s", id1)
	}
}
```

Write `internal/pkg/middleware/security_test.go`:
```go
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestSecurityHeaders(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := SecurityHeaders(func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	if err := handler(c); err != nil {
		t.Fatalf("unexpected handler error: %v", err)
	}

	expectedHeaders := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"X-XSS-Protection":       "1; mode=block",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}

	for k, v := range expectedHeaders {
		if got := rec.Header().Get(k); got != v {
			t.Errorf("header %s: expected %q, got %q", k, v, got)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /home/rafii/repos/go-starter && go test ./internal/pkg/utils ./internal/pkg/middleware -run "TestNewUUIDv7|TestSecurityHeaders"`
Expected: FAIL compilation with "undefined: NewUUIDv7" and "undefined: SecurityHeaders".

- [ ] **Step 3: Implement UUIDv7 and SecurityHeaders**

Create `internal/pkg/utils/uuid.go`:
```go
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

	// Version 7: set bits 4-7 of byte 6 to 0111
	value[6] = (value[6] & 0x0f) | 0x70

	// Variant 1 (RFC 4122/9562): set bits 6-7 of byte 8 to 10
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
```

Create `internal/pkg/middleware/security.go`:
```go
package middleware

import "github.com/labstack/echo/v5"

// SecurityHeaders applies baseline HTTP security response headers.
func SecurityHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		res := c.Response()
		res.Header().Set("X-Content-Type-Options", "nosniff")
		res.Header().Set("X-Frame-Options", "DENY")
		res.Header().Set("X-XSS-Protection", "1; mode=block")
		res.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		return next(c)
	}
}
```

Update `internal/app/app.go` to set `IPExtractor`, apply `SecurityHeaders`, and expose pagination/node headers in CORS:
```go
func (a *App) SetRouter() *echo.Echo {
	e := echo.New()
	e.IPExtractor = func(req *http.Request) string {
		if cfIP := strings.TrimSpace(req.Header.Get("CF-Connecting-IP")); cfIP != "" {
			return cfIP
		}
		if realIP := strings.TrimSpace(req.Header.Get("X-Real-IP")); realIP != "" {
			return realIP
		}
		if xff := strings.TrimSpace(req.Header.Get("X-Forwarded-For")); xff != "" {
			if i := strings.Index(xff, ","); i != -1 {
				return strings.TrimSpace(xff[:i])
			}
			return xff
		}
		ra := req.RemoteAddr
		if host, _, err := net.SplitHostPort(ra); err == nil {
			return host
		}
		return ra
	}
	return e
}
```
In `a.Initialize()` of `internal/app/app.go`:
```go
	a.r = a.SetRouter()
	a.r.Use(middleware.Recover())
	a.r.Use(securitymw.SecurityHeaders)
	a.r.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:  []string{config.GetString("APP_FRONTEND_URL")},
		ExposeHeaders: []string{"X-Total-Count", "X-Page", "X-Limit", "X-Total-Pages", "X-Backend-Node"},
	}))
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/rafii/repos/go-starter && go test ./internal/pkg/utils ./internal/pkg/middleware -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /home/rafii/repos/go-starter
git add internal/pkg/utils/uuid.go internal/pkg/utils/uuid_test.go internal/pkg/middleware/security.go internal/pkg/middleware/security_test.go internal/app/app.go
git commit --no-gpg-sign -m "feat(core): add UUIDv7 generator, security headers, and IP extractor"
```

---

### Task 2: Update User Entity and Migration Schema to UUIDv7 and RBAC Fields

**Files:**
- Modify: `modules/users/domain/entity/user.go`
- Modify: `internal/database/migrations/20260812_000001_create_users_tables.sql`
- Modify: `internal/database/migrations/20260812_000002_create_password_reset_tokens_table.sql`
- Modify: `modules/auth/domain/entity/password_reset_token.go`

**Interfaces:**
- Consumes: `utils.NewUUIDv7()`, `database.T("users")`.
- Produces:
  - `entity.User` with `ID string`, `IsAdmin bool`, `RoleID *string`, `RoleName string`, `Permissions []string`.
  - Updated SQL schema for users using `VARCHAR(36) PRIMARY KEY`.

- [ ] **Step 1: Write test for User UUIDv7 BeforeCreate hook and role defaults**

Add to `modules/users/domain/entity/user_test.go`:
```go
package entity

import (
	"testing"
	"go-starter/internal/pkg/utils"
)

func TestUserBeforeCreate(t *testing.T) {
	u := NewUser("Test", "User", "testuser", "test@example.com", "secret")
	if !utils.IsValidUUID(u.ID) {
		t.Fatalf("expected NewUser to generate valid UUIDv7 ID, got: %s", u.ID)
	}

	u2 := &User{FirstName: "NoID"}
	if err := u2.BeforeCreate(nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !utils.IsValidUUID(u2.ID) {
		t.Fatalf("expected BeforeCreate to populate UUIDv7, got: %s", u2.ID)
	}
}
```

- [ ] **Step 2: Run test to verify failure**

Run: `cd /home/rafii/repos/go-starter && go test ./modules/users/domain/entity -run TestUserBeforeCreate`
Expected: FAIL compilation (types or methods mismatched).

- [ ] **Step 3: Update User entity and SQL migrations**

Update `modules/users/domain/entity/user.go`:
```go
package entity

import (
	"time"

	"go-starter/internal/pkg/database"
	"go-starter/internal/pkg/utils"
	"gorm.io/gorm"
)

type UserProfileLink struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string    `gorm:"type:varchar(36);not null;index" json:"user_id"`
	Title     string    `gorm:"type:varchar(100);not null" json:"title"`
	URL       string    `gorm:"type:varchar(255);not null" json:"url"`
	Icon      string    `gorm:"type:varchar(50)" json:"icon"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (l *UserProfileLink) BeforeCreate(_ *gorm.DB) error {
	if l.ID == "" {
		l.ID = utils.NewUUIDv7()
	}
	return nil
}

func (*UserProfileLink) TableName() string {
	return database.T("user_profile_links")
}

type UserSocialMedia struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string    `gorm:"type:varchar(36);not null;index" json:"user_id"`
	Platform  string    `gorm:"type:varchar(50);not null" json:"platform"`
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

type UserBadge struct {
	ID          string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID      string    `gorm:"type:varchar(36);not null;index" json:"user_id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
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

type User struct {
	ID                    string              `gorm:"primaryKey;type:varchar(36)" json:"id"`
	FirstName             string              `json:"first_name"`
	LastName              string              `json:"last_name"`
	Username              string              `json:"username" gorm:"type:varchar(50)"`
	Email                 string              `json:"email"`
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

func (*User) TableName() string {
	return database.T("users")
}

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
```

Update `internal/database/migrations/20260812_000001_create_users_tables.sql` to use `VARCHAR(36)` IDs, `is_admin`, and `role_id`:
```sql
CREATE TABLE IF NOT EXISTS core.users (
    id VARCHAR(36) PRIMARY KEY,
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    username VARCHAR(50),
    email VARCHAR(255) UNIQUE,
    is_admin BOOLEAN DEFAULT FALSE,
    role_id VARCHAR(36),
    avatar VARCHAR(255),
    banner VARCHAR(255),
    bio TEXT,
    location VARCHAR(100),
    website VARCHAR(255),
    verified_at TIMESTAMP,
    auth_provider VARCHAR(20) DEFAULT 'local',
    google_id VARCHAR(100),
    password VARCHAR(255),
    refresh_token CHAR(64),
    refresh_token_expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```
Ensure child tables (`user_profile_links`, `user_social_medias`, `user_badges`, `user_custom_sections`) use `id VARCHAR(36)` and `user_id VARCHAR(36) REFERENCES core.users(id) ON DELETE CASCADE`.
Update `internal/database/migrations/20260812_000002_create_password_reset_tokens_table.sql`:
`user_id VARCHAR(36) NOT NULL REFERENCES core.users(id) ON DELETE CASCADE`.
Update `modules/auth/domain/entity/password_reset_token.go`:
`UserID string` instead of uint.

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/rafii/repos/go-starter && go test ./modules/users/domain/entity -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /home/rafii/repos/go-starter
git add modules/users/domain/entity/user.go modules/users/domain/entity/user_test.go modules/auth/domain/entity/password_reset_token.go internal/database/migrations/
git commit --no-gpg-sign -m "refactor(users): migrate User and child entities to UUIDv7 and add RBAC fields"
```

---

### Task 3: Roles & RBAC Module (`modules/roles`)

**Files:**
- Create: `modules/roles/domain/entity/role.go`
- Create: `modules/roles/domain/entity/role_permission.go`
- Create: `modules/roles/domain/service/menu_registry.go`
- Create: `modules/roles/domain/service/menu_registry_test.go`
- Create: `modules/roles/domain/service/role_service.go`
- Create: `modules/roles/domain/service/role_service_test.go`
- Create: `modules/roles/domain/repository/role_repository.go`
- Create: `modules/roles/domain/repository/role_repository_impl.go`
- Create: `modules/roles/dto/request/role_request.go`
- Create: `modules/roles/dto/response/role_response.go`
- Create: `modules/roles/handler/role_handler.go`
- Create: `modules/roles/module.go`
- Modify: `main.go`

**Interfaces:**
- Consumes: GORM DB, Echo v5, `database.T(...)`, `utils.NewUUIDv7()`, `utils.Response`.
- Produces:
  - `roles.NewModule() *Module`
  - Routes: `/api/v1/roles/*` protected by `RequireSuperAdmin`
  - Seeding: default system role `User` with `workspace.dashboard`, `settings.profile`.

- [ ] **Step 1: Write failing test for Menu Registry and Role Service**

Create `modules/roles/domain/service/menu_registry_test.go`:
```go
package service

import "testing"

func TestGetMenuRegistry(t *testing.T) {
	registry := GetMenuRegistry()
	if len(registry) == 0 {
		t.Fatal("expected non-empty menu registry")
	}

	expectedKeys := []string{"workspace.dashboard", "users.management", "roles.management", "settings.profile"}
	for _, key := range expectedKeys {
		if !IsValidMenuKey(key) {
			t.Fatalf("expected menu key %s to be valid", key)
		}
	}

	if IsValidMenuKey("non_existent_key") {
		t.Fatal("expected invalid menu key to return false")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /home/rafii/repos/go-starter && go test ./modules/roles/domain/service -run TestGetMenuRegistry`
Expected: FAIL compilation ("no such package modules/roles/domain/service").

- [ ] **Step 3: Implement `modules/roles` entities, registry, repository, service, and handler**

Create `modules/roles/domain/entity/role.go`:
```go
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
```

Create `modules/roles/domain/entity/role_permission.go`:
```go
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
```

Create `modules/roles/domain/service/menu_registry.go`:
```go
package service

type MenuItem struct {
	Key      string `json:"key"`
	GroupKey string `json:"group_key"`
	TitleKey string `json:"title_key"`
	Path     string `json:"path"`
}

var standardMenuRegistry = []MenuItem{
	{Key: "workspace.dashboard", GroupKey: "nav.workspace", TitleKey: "nav.dashboard", Path: "/app"},
	{Key: "users.management", GroupKey: "nav.administration", TitleKey: "nav.users", Path: "/app/users"},
	{Key: "roles.management", GroupKey: "nav.administration", TitleKey: "nav.roles", Path: "/app/roles"},
	{Key: "settings.profile", GroupKey: "nav.settings", TitleKey: "nav.settings", Path: "/app/settings"},
}

func GetMenuRegistry() []MenuItem {
	return append([]MenuItem(nil), standardMenuRegistry...)
}

func IsValidMenuKey(key string) bool {
	for _, item := range standardMenuRegistry {
		if item.Key == key {
			return true
		}
	}
	return false
}
```

Create `modules/roles/domain/repository/role_repository.go` and `role_repository_impl.go` (GORM implementation of `FindAll`, `FindByID`, `FindByName`, `Create`, `Update`, `Delete`, `SetRolePermissions`).
Create `modules/roles/domain/service/role_service.go` and `modules/roles/domain/service/role_service_test.go`.
Create `modules/roles/dto/request/role_request.go` and `dto/response/role_response.go`.
Create `modules/roles/handler/role_handler.go`.
Create `modules/roles/module.go` implementing `Initialize`, `RegisterRoutes`, and `Migrations()` (seeds default `User` role with `workspace.dashboard` and `settings.profile`, backfills users where `role_id IS NULL AND is_admin = false`).
Register `roles.NewModule()` in `main.go`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/rafii/repos/go-starter && go test ./modules/roles/... -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /home/rafii/repos/go-starter
git add modules/roles/ main.go
git commit --no-gpg-sign -m "feat(roles): implement RBAC roles module, menu registry, and seed data"
```

---

### Task 4: RBAC Middlewares (`RequirePermission` and `RequireSuperAdmin`)

**Files:**
- Create: `internal/pkg/middleware/permission.go`
- Create: `internal/pkg/middleware/permission_test.go`
- Modify: `internal/pkg/middleware/auth.go`

**Interfaces:**
- Consumes: Echo context, JWT claims, `database.DB`.
- Produces:
  - `middleware.RequirePermission(menuKey string) echo.MiddlewareFunc`
  - `middleware.RequireAdmin echo.MiddlewareFunc`
  - `middleware.RequireSuperAdmin echo.MiddlewareFunc`

- [ ] **Step 1: Write test for RequirePermission and RequireSuperAdmin**

Create `internal/pkg/middleware/permission_test.go`:
```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /home/rafii/repos/go-starter && go test ./internal/pkg/middleware -run "TestRequirePermission"`
Expected: FAIL compilation ("undefined: RequirePermission").

- [ ] **Step 3: Implement `permission.go` and update `auth.go`**

Implement `internal/pkg/middleware/permission.go` following `ruang-tukar`'s RBAC validation flow with `PermissionValidator` hook and database fallback.
Update `internal/pkg/middleware/auth.go` to provide `RequireSuperAdmin` and update `RequireAdmin` to check `is_admin` claims.

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/rafii/repos/go-starter && go test ./internal/pkg/middleware -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /home/rafii/repos/go-starter
git add internal/pkg/middleware/permission.go internal/pkg/middleware/permission_test.go internal/pkg/middleware/auth.go
git commit --no-gpg-sign -m "feat(auth): implement RequirePermission RBAC middleware and RequireSuperAdmin"
```

---

### Task 5: Health Check Module (`modules/health`)

**Files:**
- Create: `modules/health/errs/health_errors.go`
- Create: `modules/health/handler/health_handler.go`
- Create: `modules/health/handler/health_handler_test.go`
- Create: `modules/health/module.go`
- Modify: `main.go`

**Interfaces:**
- Consumes: Echo router, `config.GetStringOrDefault`, `database.DB`.
- Produces:
  - Route `GET /api/v1/health`
  - Sets header `X-Backend-Node: <instance-id>`
  - Returns JSON `{status, instance, uptime, database, timestamp}`.

- [ ] **Step 1: Write test for HealthHandler**

Create `modules/health/handler/health_handler_test.go`:
```go
package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestHealthCheck(t *testing.T) {
	os.Setenv("APP_INSTANCE_ID", "test-pod-1")
	defer os.Unsetenv("APP_INSTANCE_ID")

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	h := NewHealthHandler()
	if err := h.Check(c); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if node := rec.Header().Get("X-Backend-Node"); node != "test-pod-1" {
		t.Fatalf("expected X-Backend-Node to be test-pod-1, got: %s", node)
	}

	var res map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	data, ok := res["data"].(map[string]interface{})
	if !ok || data["instance"] != "test-pod-1" {
		t.Fatalf("expected instance in data payload to be test-pod-1, got: %v", data)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /home/rafii/repos/go-starter && go test ./modules/health/handler`
Expected: FAIL compilation ("no such package modules/health/handler").

- [ ] **Step 3: Implement `modules/health` and register in `main.go`**

Implement `modules/health/errs/health_errors.go`, `modules/health/handler/health_handler.go`, and `modules/health/module.go`.
Register `health.NewModule()` in `main.go`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /home/rafii/repos/go-starter && go test ./modules/health/... -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /home/rafii/repos/go-starter
git add modules/health/ main.go
git commit --no-gpg-sign -m "feat(health): add health check module with instance node identification"
```

---

### Task 6: Decoupled Migration Runner & Standalone Docker Compilation

**Files:**
- Modify: `cmd/migrate/main.go`
- Modify: `internal/app/app.go`
- Modify: `Dockerfile`

**Interfaces:**
- Consumes: `migrate.Runner`, all modules implementing `migratableModule` interface.
- Produces:
  - `./bin/migrate` binary running both SQL files and module schema migrations.
  - Multi-stage Dockerfile outputting `/app/main` and `/app/migrate`.
  - `app.Migrate()` standalone function on `App` struct.

- [ ] **Step 1: Check `cmd/migrate/main.go` runs with go run**

Verify current `cmd/migrate/main.go`:
Run: `cd /home/rafii/repos/go-starter && go run ./cmd/migrate status`
Check behavior.

- [ ] **Step 2: Update `cmd/migrate/main.go` to run module migrations**

Port `runModuleMigrations(db *gorm.DB)` from `ruang-tukar/cmd/migrate/main.go` adapted for `go-starter` modules (`user`, `roles`, `auth`, `health`).
Add Docker container path fallback for `/app/internal/database/migrations`.
In `internal/app/app.go`, remove automatic migrations from `a.Initialize()` and add `func (a *App) Migrate() error`.

- [ ] **Step 3: Update `Dockerfile` to build both `main` and `migrate`**

Update `Dockerfile`:
```dockerfile
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o migrate ./cmd/migrate

FROM gcr.io/distroless/static-debian12

WORKDIR /app

COPY --from=builder /app/main .
COPY --from=builder /app/migrate .
COPY --from=builder /app/internal/database/migrations ./internal/database/migrations

EXPOSE 8080

CMD ["./main"]
```

- [ ] **Step 4: Verify migration compilation**

Run: `cd /home/rafii/repos/go-starter && go build -o bin/migrate ./cmd/migrate && go build -o main .`
Expected: Build succeeds without errors.

- [ ] **Step 5: Commit**

```bash
cd /home/rafii/repos/go-starter
git add cmd/migrate/main.go internal/app/app.go Dockerfile
git commit --no-gpg-sign -m "feat(migrate): decouple app startup from migrations and build migrate in Docker"
```

---

### Task 7: Nginx Gateway Load Balancer, Multi-Pod Compose, and Deploy Script

**Files:**
- Create: `deployments/nginx/nginx.conf`
- Create: `deployments/nginx/docker-entrypoint.sh`
- Create: `deployments/docker/entrypoint.sh`
- Modify: `docker-compose.yml`
- Modify: `Makefile`

**Interfaces:**
- Consumes: Docker Compose, Nginx image.
- Produces:
  - Nginx gateway listening on `:8080` (or `PORT`) reverse proxying to `app-1:8080` and `app-2:8080`.
  - Instant upstream failover on connection error or 502/503/504.
  - One-off `migrate` container execution before pod start.
  - `make deploy` and `make docker-up` Makefile targets.

- [ ] **Step 1: Create Nginx gateway configuration and templating script**

Create `deployments/nginx/nginx.conf`:
```nginx
map $http_cf_connecting_ip $client_real_ip {
    default $http_cf_connecting_ip;
    ""      $remote_addr;
}

upstream backend {
__BACKEND_UPSTREAM__
}

server {
    listen 80;
    server_name _;

    client_max_body_size 20m;

    proxy_connect_timeout 2s;
    proxy_send_timeout 60s;
    proxy_read_timeout 60s;

    proxy_next_upstream error timeout http_502 http_503 http_504;
    proxy_next_upstream_tries 2;
    proxy_next_upstream_timeout 4s;

    location / {
        proxy_pass http://backend;
        proxy_http_version 1.1;

        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $client_real_ip;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-Host $host;
        proxy_set_header X-Forwarded-Port $server_port;
        proxy_set_header CF-Connecting-IP $http_cf_connecting_ip;
    }

    error_page 500 502 503 504 /50x.html;
    location = /50x.html {
        root /usr/share/nginx/html;
    }
}
```

Create `deployments/nginx/docker-entrypoint.sh`:
```bash
#!/bin/sh
set -eu

CONF="${NGINX_CONF:-/etc/nginx/conf.d/default.conf}"
RAW_UPSTREAM="${BACKEND_UPSTREAM:-app-1:8080,app-2:8080}"

if [ -f "$CONF" ]; then
  clean_list=$(echo "$RAW_UPSTREAM" | tr ',' ' ')
  UPSTREAMS=""
  for s in $clean_list; do
    UPSTREAMS="${UPSTREAMS}    server ${s} max_fails=2 fail_timeout=20s;\n"
  done
  awk -v r="$(printf "%b" "$UPSTREAMS")" '{gsub(/__BACKEND_UPSTREAM__/, r)}1' "$CONF" > "${CONF}.tmp" && mv "${CONF}.tmp" "$CONF"
fi

exec nginx -g 'daemon off;'
```
Make executable: `chmod +x deployments/nginx/docker-entrypoint.sh`.

- [ ] **Step 2: Create orchestrator `deployments/docker/entrypoint.sh`**

Create `deployments/docker/entrypoint.sh` with chmod +x:
```bash
#!/bin/sh
set -eu

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
if [ -f "$SCRIPT_DIR/../../docker-compose.yml" ]; then
    cd "$SCRIPT_DIR/../.."
fi

if [ -x "/app/migrate" ] || [ -x "./migrate" ]; then
    MIGRATE_BIN="/app/migrate"
    [ -x "./migrate" ] && MIGRATE_BIN="./migrate"
    "$MIGRATE_BIN" up

    if [ "$#" -gt 0 ]; then
        exec "$@"
    fi
    exit 0
fi

if command -v docker >/dev/null 2>&1; then
    COMPOSE="docker compose"
    if ! docker compose version >/dev/null 2>&1; then
        COMPOSE="docker-compose"
    fi

    $COMPOSE run --rm migrate

    if [ "$#" -gt 0 ]; then
        exec "$@"
    else
        $COMPOSE up -d app-1 app-2 load-balancer
    fi
else
    echo "Neither migrate binary nor docker command found." >&2
    exit 1
fi
```
Make executable: `chmod +x deployments/docker/entrypoint.sh`.

- [ ] **Step 3: Update `docker-compose.yml` and `Makefile`**

Configure `docker-compose.yml`:
```yaml
services:
  migrate:
    image: go-starter:latest
    build:
      context: .
      dockerfile: Dockerfile
    command: ["./migrate", "up"]
    networks:
      - infrastructure
    env_file:
      - .env

  app-1:
    container_name: go-starter-pod-1
    image: go-starter:latest
    build:
      context: .
      dockerfile: Dockerfile
    restart: always
    environment:
      - APP_INSTANCE_ID=go-starter-pod-1
    networks:
      - infrastructure
    env_file:
      - .env
    depends_on:
      migrate:
        condition: service_completed_successfully

  app-2:
    container_name: go-starter-pod-2
    image: go-starter:latest
    restart: always
    environment:
      - APP_INSTANCE_ID=go-starter-pod-2
    networks:
      - infrastructure
    env_file:
      - .env
    depends_on:
      migrate:
        condition: service_completed_successfully

  load-balancer:
    container_name: go-starter-lb
    image: nginx:alpine
    restart: always
    ports:
      - "${PORT:-8080}:80"
    volumes:
      - ./deployments/nginx/nginx.conf:/etc/nginx/conf.d/default.conf:ro
      - ./deployments/nginx/docker-entrypoint.sh:/entrypoint.sh:ro
    entrypoint: ["/entrypoint.sh"]
    environment:
      - BACKEND_UPSTREAM=app-1:8080,app-2:8080
    networks:
      - infrastructure
    depends_on:
      - app-1
      - app-2

networks:
  infrastructure:
    driver: bridge
    name: go-starter-infra
```
Update `Makefile` targets:
- `docker-up`: `$(DOCKER_COMPOSE) build --no-cache && ./deployments/docker/entrypoint.sh`
- `deploy`: `$(DOCKER_COMPOSE) build --no-cache && ./deployments/docker/entrypoint.sh`

- [ ] **Step 4: Verify syntax and configuration files**

Verify shell scripts execute without syntax errors (`sh -n deployments/nginx/docker-entrypoint.sh && sh -n deployments/docker/entrypoint.sh`).
Expected: exit code 0.

- [ ] **Step 5: Commit**

```bash
cd /home/rafii/repos/go-starter
git add deployments/ docker-compose.yml Makefile
git commit --no-gpg-sign -m "feat(deploy): implement multi-pod backend load balancing with Nginx and deploy orchestrator"
```

---

### Task 8: End-to-End Build, Test Suite, and Documentation Sync

**Files:**
- Modify: `README.md`
- Test: All repository unit tests

**Interfaces:**
- Consumes: `go test ./...`, `go build`.
- Produces: Clean, passing test suite and updated README documenting multi-pod architecture and roles RBAC.

- [ ] **Step 1: Run full test suite across entire project**

Run: `cd /home/rafii/repos/go-starter && go test ./... -v`
Expected: ALL test suites PASS with zero failures.

- [ ] **Step 2: Build both binaries to ensure clean compilation**

Run: `cd /home/rafii/repos/go-starter && go build -o main . && go build -o bin/migrate ./cmd/migrate`
Expected: Exit code 0, binaries produced. Clean up temporary local binaries `rm -f main bin/migrate`.

- [ ] **Step 3: Update documentation in `README.md`**

Update `README.md` with sections detailing:
- Multi-pod load balancing architecture (`load-balancer`, `go-starter-pod-1`, `go-starter-pod-2`).
- Roles & RBAC (`modules/roles`, permissions, `RequirePermission`).
- Health check verification (`curl -I http://localhost:8080/api/v1/health` verifying `X-Backend-Node`).

- [ ] **Step 4: Commit**

```bash
cd /home/rafii/repos/go-starter
git add README.md
git commit --no-gpg-sign -m "docs: update README with multi-pod load balancer and RBAC roles documentation"
```
