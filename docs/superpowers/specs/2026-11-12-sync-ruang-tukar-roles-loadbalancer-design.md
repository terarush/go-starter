# Design Specification: Sync Roles, Multi-Pod Load Balancer, and Core Architecture from Ruang-Tukar to Go-Starter

**Date:** 2026-11-12  
**Status:** Approved  
**Author:** AI Assistant & User  
**Target Repository:** `/home/rafii/repos/go-starter`  
**Reference Repository:** `/home/rafii/repos/ruang-tukar`

---

## 1. Executive Summary

This specification defines the architectural synchronization from `ruang-tukar` into `go-starter`. `go-starter` is a modular Go application built with Echo v5, GORM, and DDD principles. This upgrade introduces:
1. **Roles & Granular RBAC (`modules/roles`)**: Full role management, role permissions table, generic minimal seed (`User` role with basic permissions and `Super Admin` bypass), and `RequirePermission` / `RequireSuperAdmin` middlewares.
2. **Multi-Pod Backend & Nginx Load Balancer (`pod` architecture)**: Two backend pods (`app-1` and `app-2`) running in a shared Docker network with `APP_INSTANCE_ID`, fronted by an Nginx reverse-proxy load balancer with dynamic upstream templating and instantaneous upstream failover.
3. **Health Check Module (`modules/health`)**: `/api/v1/health` providing node identification via `X-Backend-Node` header and JSON payload for load balancer distribution verification, database ping, and uptime.
4. **Standalone Database Migration Orchestration**: Multi-stage Dockerfile compiling both `/app/main` and `/app/migrate`, decoupled app boot without in-process migration collisions, a dedicated `migrate` Docker compose service, and a deployment orchestrator script (`deployments/docker/entrypoint.sh`).
5. **Core Utilities & Middleware**: UUIDv7 ID generator, client Real IP extraction (`CF-Connecting-IP`, `X-Real-IP`, `X-Forwarded-For`), HTTP Security Headers middleware, and CORS exposed headers.

---

## 2. Architecture & Components

### 2.1 Multi-Pod & Nginx Gateway Architecture

```
                       [ Client / Frontend / Curl ]
                                    |
                                    v (:8080)
                +---------------------------------------+
                |    Nginx Gateway / Load Balancer      |
                |  (deployments/nginx/docker-entrypoint)|
                +-------------------+-------------------+
                                    |
            +-----------------------+-----------------------+
            | (failover: 2s timeout | (round-robin upstream)|
            v                       v                       v
+-----------------------+ +-----------------------+ +-----------------------+
|  go-starter-pod-1     | |  go-starter-pod-2     | |  migrate (one-off)    |
|  (app-1:8080)         | |  (app-2:8080)         | |  (runs migrate up)    |
|  APP_INSTANCE_ID=     | |  APP_INSTANCE_ID=     | +-----------------------+
|  go-starter-pod-1     | |  go-starter-pod-2     |
+-----------+-----------+ +-----------+-----------+
            |                         |
            +------------+------------+
                         v
                +-----------------+
                |   PostgreSQL    |
                +-----------------+
```

#### Nginx Load Balancer Configuration (`deployments/nginx/`)
- `deployments/nginx/nginx.conf`:
  - Upstream block with dynamic templated placeholder:
    ```nginx
    upstream backend {
    __BACKEND_UPSTREAM__
    }
    ```
  - Upstream parameters: `max_fails=2 fail_timeout=20s`.
  - Proxy connect timeout: `proxy_connect_timeout 2s` (rapid dead-node detection).
  - Proxy failover: `proxy_next_upstream error timeout http_502 http_503 http_504; proxy_next_upstream_tries 2; proxy_next_upstream_timeout 4s;`.
  - Header forwarding: `CF-Connecting-IP`, `X-Real-IP`, `X-Forwarded-For`, `X-Forwarded-Proto`, `Host`.
  - Reverse proxy path:
    - `/api/` -> `http://backend`
    - `/` -> fallback / status page
- `deployments/nginx/docker-entrypoint.sh`:
  - Reads `$BACKEND_UPSTREAM` (default: `app-1:8080,app-2:8080`), formats each item into `server <item> max_fails=2 fail_timeout=20s;`, replaces `__BACKEND_UPSTREAM__` in `/etc/nginx/conf.d/default.conf`, and executes `nginx -g 'daemon off;'`.

#### Docker Compose Specification (`docker-compose.yml`)
- `migrate`:
  - Image: `go-starter:latest`
  - Command: `["./migrate", "up"]`
  - Networks: `infrastructure`
  - Env file: `.env`
- `app-1`:
  - Container name: `go-starter-pod-1`
  - Image: `go-starter:latest`
  - Restart: `always`
  - Environment: `APP_INSTANCE_ID=go-starter-pod-1`
  - Networks: `infrastructure`
  - Depends on: `migrate` (`condition: service_completed_successfully`)
- `app-2`:
  - Container name: `go-starter-pod-2`
  - Image: `go-starter:latest`
  - Restart: `always`
  - Environment: `APP_INSTANCE_ID=go-starter-pod-2`
  - Networks: `infrastructure`
  - Depends on: `migrate` (`condition: service_completed_successfully`)
- `load-balancer`:
  - Container name: `go-starter-lb`
  - Image: `nginx:alpine`
  - Restart: `always`
  - Ports: `["${PORT:-8080}:80"]`
  - Volumes:
    - `./deployments/nginx/nginx.conf:/etc/nginx/conf.d/default.conf:ro`
    - `./deployments/nginx/docker-entrypoint.sh:/docker-entrypoint.d/40-upstream.sh:ro`
  - Environment:
    - `BACKEND_UPSTREAM=app-1:8080,app-2:8080`
  - Networks: `infrastructure`
  - Depends on: `app-1`, `app-2`
- Network: `infrastructure` (bridge, name: `go-starter-infra`).

---

### 2.2 Health Check Module (`modules/health`)

- **Files**:
  - `modules/health/module.go`
  - `modules/health/handler/health_handler.go`
  - `modules/health/errs/health_errors.go`
- **Behavior**:
  - Route: `GET /api/v1/health`
  - Retrieves `APP_INSTANCE_ID` from environment (fallback to `os.Hostname()`).
  - Sets response header `X-Backend-Node: <instance-id>`.
  - Pings database via `database.DB.DB().Ping()`.
  - Calculates uptime from server initialization timestamp.
  - Returns structured JSON response conforming to `utils.Response`.

---

### 2.3 Roles & Granular RBAC (`modules/roles`)

#### Database Schema
- **`core.roles`**:
  - `id`: `VARCHAR(36)` Primary Key (UUIDv7)
  - `name`: `VARCHAR(50)` NOT NULL UNIQUE
  - `description`: `VARCHAR(255)`
  - `is_system`: `BOOLEAN DEFAULT FALSE`
  - `created_at`, `updated_at`: `TIMESTAMP`
- **`core.role_permissions`**:
  - `id`: `VARCHAR(36)` Primary Key (UUIDv7)
  - `role_id`: `VARCHAR(36)` NOT NULL, indexed, Foreign Key to `roles(id)` ON DELETE CASCADE
  - `menu_key`: `VARCHAR(100)` NOT NULL, indexed
  - Unique composite index: `(role_id, menu_key)`
  - `created_at`: `TIMESTAMP`

#### Menu Registry & Seeding
- `modules/roles/domain/service/menu_registry.go`:
  - Menu Items:
    1. `workspace.dashboard` (Group: `nav.workspace`, Title: `Dashboard`, Path: `/app`)
    2. `users.management` (Group: `nav.administration`, Title: `Users`, Path: `/app/users`)
    3. `roles.management` (Group: `nav.administration`, Title: `Roles`, Path: `/app/roles`)
    4. `settings.profile` (Group: `nav.settings`, Title: `Profile`, Path: `/app/settings`)
- `modules/roles/module.go`:
  - `Migrations()` runs `m.db.AutoMigrate(&entity.Role{}, &entity.RolePermission{})`.
  - Seeds default system role `User` with `workspace.dashboard` and `settings.profile` permissions.
  - Backfills existing users: sets `users.role_id` to default `User` role where `role_id IS NULL AND is_admin = false`.
  - Promotes legacy admin users where `role = 'admin'` to `is_admin = true`.

#### Middlewares
- `internal/pkg/middleware/permission.go`:
  - `RequirePermission(menuKey string)`:
    - Bypasses check if token has `is_admin: true` or `role: "admin"` / `"super_admin"`.
    - Looks up `role_id` from token claims (or queries `users` table as fallback).
    - Checks count in `role_permissions` for `(role_id, menu_key)`.
    - Returns 403 `AUTH_FORBIDDEN_PERMISSION` if unauthorized.
- `internal/pkg/middleware/auth.go`:
  - Enhanced `RequireAdmin` & `RequireSuperAdmin` checking `is_admin` claims.

#### User Entity & Migration Updates
- `modules/users/domain/entity/user.go`:
  - Primary key `ID` type: `string` (UUIDv7).
  - Add fields: `IsAdmin bool`, `RoleID *string`, `RoleName string` (`gorm:"-"`), `Permissions []string` (`gorm:"-"`).
  - `BeforeCreate` hook: assigns UUIDv7 and sets `RoleID` to default `User` role if nil and not admin.
- Migration file `20260812_000001_create_users_tables.sql`:
  - Update `id VARCHAR(36) PRIMARY KEY` and child foreign keys to `VARCHAR(36)`.
  - Add columns `is_admin BOOLEAN DEFAULT FALSE` and `role_id VARCHAR(36)`.

---

### 2.4 Standalone Migration Runner & Docker Deploy

#### Dockerfile Updates
- Multi-stage build in `Dockerfile`:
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

#### Migration CLI & Module Migrations (`cmd/migrate/main.go`)
- On `migrate up`:
  1. Executes raw SQL migration runner (`r.Up()`).
  2. Executes module schema migrations (`runModuleMigrations(db)`) for `user`, `roles`, `auth`, `health`.
- Directory fallback: inspects `DefaultDir` or `/app/internal/database/migrations` when running inside container.

#### Deployment Script (`deployments/docker/entrypoint.sh`)
- Detects environment:
  - If binary `./migrate` exists: runs `./migrate up`.
  - If running on Docker host: runs `docker compose run --rm migrate`, then boots backend pods and load balancer.

---

### 2.5 Core Infrastructure & Security Utilities

1. **UUIDv7 Generator (`internal/pkg/utils/uuid.go`)**:
   - `NewUUIDv7() string`: Generates RFC 9562 UUIDv7 with 48-bit millisecond timestamp and cryptographic randomness.
   - `IsValidUUID(id string) bool`: Validates 36-character hyphenated UUID strings.
2. **Security Headers Middleware (`internal/pkg/middleware/security.go`)**:
   - Injected into Echo root router in `internal/app/app.go`.
   - Headers: `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `X-XSS-Protection: 1; mode=block`, `Referrer-Policy: strict-origin-when-cross-origin`.
3. **Echo IP Extractor (`internal/app/app.go`)**:
   - Resolves client IP from `CF-Connecting-IP`, `X-Real-IP`, `X-Forwarded-For` (first entry), or `net.SplitHostPort(req.RemoteAddr)`.
4. **CORS Expose Headers**:
   - Exposes `X-Total-Count`, `X-Page`, `X-Limit`, `X-Total-Pages`, and `X-Backend-Node`.

---

## 3. Data Flow & Request Lifecycle

```
Client Request
      |
      v
[ Nginx Gateway (:8080) ]
      |  (Templets upstream: app-1:8080, app-2:8080)
      |  (Detects failure -> auto failover within 2s)
      v
[ Echo Router on Pod ]
      |-- 1. IPExtractor (resolves client Real IP)
      |-- 2. Recover Middleware
      |-- 3. Security Headers Middleware
      |-- 4. CORS Middleware
      |-- 5. Route Handler
               |-- Auth Middleware (extracts JWT & user claims)
               |-- RequirePermission / RequireSuperAdmin (checks RBAC)
               |-- Domain Service & Repository
               v
         PostgreSQL DB
```

---

## 4. Verification & Testing Strategy

1. **Unit & Service Tests**:
   - `internal/pkg/utils/uuid_test.go`: Verify UUIDv7 format, ordering, and uniqueness.
   - `internal/pkg/middleware/permission_test.go`: Test Super Admin bypass, valid permissions, missing permissions (403), and empty role fallback.
   - `modules/roles/domain/service/role_service_test.go`: Test Role CRUD, duplicate name rejection, system role deletion prevention.
   - `modules/roles/domain/service/menu_registry_test.go`: Validate menu registry structure and `IsValidMenuKey`.
2. **Migration & Build Verification**:
   - `go test ./...` in `go-starter` must pass with zero failures.
   - `go build -o main .` and `go build -o bin/migrate ./cmd/migrate` must succeed.
3. **Multi-Pod Load Balancing Verification**:
   - Build docker images and start multi-pod stack via docker compose.
   - Run multiple requests to `http://localhost:8080/api/v1/health` and verify alternating `X-Backend-Node` headers (`go-starter-pod-1` and `go-starter-pod-2`).
   - Stop `app-1` container; verify immediate failover to `app-2` without client-visible errors.

---

## 5. Scope & Non-Goals

- **In Scope**:
  - Porting `modules/roles` and RBAC middleware.
  - Multi-pod Docker compose setup with Nginx load balancer and health check module.
  - Standalone migration runner in Docker.
  - UUIDv7 and Security / IP extractor middlewares.
- **Non-Goals / Excluded**:
  - Two-factor authentication (2FA) and user device session tracking (deferred).
  - Digital marketplace-specific modules (`affiliate`, `download`, `payment`, `product`, `promo`, `ticket`, `withdrawal`).
  - Frontend SPA (go-starter is a pure Go API template).
