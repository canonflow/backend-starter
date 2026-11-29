# Backend Starter

A production-minded Go backend starter built on [Fiber v3](https://gofiber.io/), [GORM](https://gorm.io/), and Redis. It ships with a clean, layered architecture (handler → usecase → repository), JWT cookie-based authentication, role-based access control (RBAC), Redis-backed rate limiting and caching, request-scoped structured logging, i18n, and a database migration toolchain — so you can start building features instead of wiring boilerplate.

> This repository is an enhanced fork of [canonflow/canonflow-go-backend-template](https://github.com/canonflow/canonflow-go-backend-template). See [Enhancements Over the Template](#enhancements-over-the-template) for what changed.

## Features

- **Layered, domain-based architecture** — each domain (`user`, `access`) owns its model, DTOs, repository, usecase, and factory; HTTP concerns live separately under `internal/http`.
- **Pluggable persistence** — repository factories + per-driver implementations (e.g. `*_repo_mysql.go`) make it straightforward to add databases beyond MySQL.
- **JWT authentication** — tokens issued as HTTP-only cookies, verified by the auth middleware, which exposes the user ID and email to handlers.
- **Role-based access control** — users ↔ roles ↔ permissions (`resource.action`), enforced per route by the `Permission` middleware. A user's permissions are resolved from MySQL and cached in Redis (15 min TTL).
- **Rate limiting** — per-route sliding-window throttling backed by Redis.
- **Redis cache facade** — generic `GetFromCache[T]` helper with a cache-aside pattern (used by the role listing).
- **Internationalization (i18n)** — JSON language files embedded into the binary (`en`, `id`), resolved per request from the `Accept-Language` header, with `:placeholder` replacement.
- **Structured logging** — request-scoped logging with [zap](https://github.com/uber-go/zap) and a request logger middleware.
- **Config from env** — type-safe config access with sensible defaults.
- **Database migrations** — versioned SQL migrations via [golang-migrate](https://github.com/golang-migrate/migrate) with `make` targets.
- **Consistent API envelope** — standard success / error / pagination response shapes, plus a response builder facade.
- **Health endpoint** — `/health` returns JSON for monitoring tools and a small HTML status page for browsers.
- **AES-256-CBC helper** — encrypt/decrypt utility for sensitive values.
- **High-performance JSON** — [sonic](https://github.com/bytedance/sonic) wired in as Fiber's JSON encoder and decoder.
- **Live reload** — [Air](https://github.com/air-verse/air) config included for local development.
- **Graceful shutdown & optional prefork** — clean termination on `SIGINT` / `SIGTERM` (10s timeout); Fiber prefork is toggled via `FIBER_PREFORK_ENABLED`.

## Tech Stack

| Concern        | Technology                                  |
| -------------- | ------------------------------------------- |
| Language       | Go 1.27                                     |
| Web framework  | Fiber v3                                    |
| ORM            | GORM (MySQL driver)                         |
| Cache / store  | Redis (go-redis, Fiber Redis storage)       |
| Auth           | JWT (golang-jwt v5) + bcrypt                |
| Validation     | go-playground/validator v10                 |
| Logging        | Uber zap                                    |
| Migrations     | golang-migrate v4                           |
| JSON codec     | bytedance/sonic (Fiber encoder/decoder)     |

## Project Structure

```
.
├── cmd
│   ├── main.go                 # Application entrypoint
│   ├── migration/              # Migration CLI (up / down [steps] / version / force / drop)
│   ├── scripts/                # Utility scripts (APP_KEY generator, UUID v7 generator)
│   └── seeder/                 # Seeder entrypoint (placeholder, not implemented yet)
├── internal
│   ├── app/                    # Bootstrap and infrastructure wiring
│   │   ├── cache/              # Cache facade + Redis cache repository
│   │   ├── context/            # Logger, locale, and Fiber context helpers
│   │   ├── facade/             # Helpers for logging, translation, response building
│   │   ├── permission/         # Permission lookup (MySQL + Redis cache)
│   │   ├── scope/              # Reusable GORM scopes (pagination, search, soft-delete, role access)
│   │   ├── security/           # AES-256-CBC encrypt/decrypt
│   │   ├── vars/               # Shared constants (context keys)
│   │   ├── bootstrap.go        # Wires repositories, usecases, handlers, middleware, routes
│   │   ├── fiber.go            # Fiber app, error handler, recover, CORS
│   │   ├── gorm.go             # Database connection
│   │   ├── redis.go            # Redis connection
│   │   └── validator.go        # Request validator
│   ├── config/                 # Type-safe env config loader
│   ├── domain
│   │   ├── user/               # model, dto, repository, usecase, factory
│   │   └── access/             # roles / permissions: dto, repository, usecase, factory
│   └── http
│       ├── delivery/           # Route registration (user, role, health)
│       ├── handler/            # HTTP handlers
│       └── middleware/         # Auth, permission, rate limiter, request logger, locale
├── lang/                       # Embedded translations (en, id) + translator
├── migrations/mysql/           # Versioned SQL migrations
├── pkg/                        # Shared packages (jwt, password, cache, response, helpers)
├── proto/                      # Protobuf definitions (gRPC scaffold)
├── tests/                      # http / grpc / lang test packages
├── .air.toml                   # Live-reload config
├── .env.example                # Environment variable template
└── makefile                    # Migration & tooling shortcuts
```

## Getting Started

### Prerequisites

- Go 1.27+
- MySQL
- Redis
- [golang-migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) (only needed to create new migration files via `make migrate-create`)
- [Air](https://github.com/air-verse/air) (optional, for live reload)

### 1. Clone and install dependencies

```bash
git clone https://github.com/canonflow/backend-starter.git
cd backend-starter
go mod download
```

### 2. Configure environment

Copy the example env file and fill in your values (database name/credentials and the Redis port are blank by default):

```bash
cp .env.example .env
```

> The app panics on startup if `.env` is missing.

Then generate a secure `APP_KEY` (used to sign JWTs). This writes a random base64-encoded 32-byte key into `.env`:

```bash
make key-generate
```

### 3. Run migrations

```bash
make migrate-up
```

This creates the `users`, `roles`, `actions`, `permissions`, `user_roles`, and `role_permissions` tables.

### 4. Seed roles and permissions

Sign-up assigns every new user the role with **ID `2`** (the default "user" role), so that role must exist before anyone can register. The migrations create the tables but **do not insert any rows**, and `cmd/seeder` is currently a placeholder — insert your roles, actions, and permissions manually (or implement the seeder) before using sign-up or any permission-protected route.

### 5. Start the server

For development with live reload:

```bash
air
```

Or run directly:

```bash
go run cmd/main.go
```

The server listens on `APP_HOST:APP_PORT` (default `localhost:8000`). In `development`, all registered routes are printed on startup.

## Configuration

All configuration is loaded from `.env`. Key variables:

| Variable                              | Description                                       | Default              |
| ------------------------------------- | ------------------------------------------------- | -------------------- |
| `APP_NAME`                            | Application name (shown on the health page)       | `backend-starter`    |
| `APP_ENV`                             | `development` or `production`                     | `development`        |
| `APP_HOST` / `APP_PORT`               | Bind host and port                                | `localhost` / `8000` |
| `APP_KEY`                             | Secret used to sign JWTs (`make key-generate`)    | —                    |
| `APP_LOCALE` / `APP_FALLBACK_LOCALE`  | Default and fallback locale for translations      | `en` / `en`          |
| `FIBER_PREFORK_ENABLED`               | Enable Fiber prefork (multi-process)              | `false`              |
| `BCRYPT_COST`                         | bcrypt hashing cost                               | `10`                 |
| `DB_DRIVER`                           | Database driver (only `mysql` supported)          | `mysql`              |
| `DB_HOST` / `DB_PORT`                 | Database host and port                            | `localhost` / `3306` |
| `DB_NAME`                             | Database name                                     | —                    |
| `DB_USERNAME` / `DB_PASSWORD`         | Database credentials                              | —                    |
| `DB_IDLE` / `DB_MAX` / `DB_LIFETIME`  | Connection pool tuning                            | `10` / `100` / `300` |
| `LOG_LEVEL`                           | zap log level                                     | `debug`              |
| `REDIS_HOST` / `REDIS_PORT`           | Redis connection                                  | `localhost` / —      |
| `REDIS_USERNAME` / `REDIS_PASSWORD`   | Redis credentials                                 | —                    |
| `CORS_ALLOW_*`                        | CORS origins, headers, methods, credentials       | see `.env.example`   |
| `JWT_DURATION_IN_MINUTES`             | Token lifetime in minutes                         | `3600`               |
| `JWT_SAME_SITE`                       | Cookie SameSite policy                            | `Lax`                |
| `JWT_PATH` / `JWT_DOMAIN`             | Cookie path and domain                            | `/` / ``             |
| `JWT_SECURE`                          | Send cookie over HTTPS only                       | `false`              |
| `JWT_HTTP_ONLY`                       | Mark auth cookie HTTP-only                        | `true`               |
| `GRPC_SERVER_HOST` / `GRPC_SERVER_PORT` | gRPC bind host and port (scaffold)              | `localhost` / `50051` |
| `GRPC_SERVER_ENABLED`                 | Enable the gRPC server (scaffold)                 | `false`              |

## API

All API routes are prefixed with `/api`. Routes are versioned (`/v1/...`).

| Method | Endpoint                | Auth | Permission         | Description                              | Rate limit |
| ------ | ----------------------- | ---- | ------------------ | ---------------------------------------- | ---------- |
| GET    | `/health`               | No   | —                  | Health check (JSON or HTML)              | —          |
| POST   | `/api/v1/user/signup`   | No   | —                  | Register a new user (default role)       | 5 / min    |
| POST   | `/api/v1/user/signin`   | No   | —                  | Authenticate and receive a JWT cookie    | 5 / min    |
| GET    | `/api/v1/user/me`       | Yes  | —                  | Return the current authenticated user    | 5 / min    |
| GET    | `/api/v1/user/permissions` | Yes | `permission.view` | List the current user's permissions      | 10 / min   |
| POST   | `/api/v1/user/signout`  | Yes  | —                  | Clear the auth cookie                    | 2 / min    |
| GET    | `/api/v1/role/`         | Yes  | —                  | Paginated list of roles (with permissions) | —        |

Authenticated routes read the JWT from an HTTP-only cookie. On sign-in the token is set automatically; subsequent requests are validated by the auth middleware. Rate limits are keyed per route and client IP.

`GET /api/v1/role/` accepts these query parameters: `page`, `per_page`, `search_column`, `search_value`, `sort_by`, `sort`.

### Request examples

Sign up:

```bash
curl -X POST http://localhost:8000/api/v1/user/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret"}'
```

Sign in (stores the auth cookie in `cookies.txt`):

```bash
curl -X POST http://localhost:8000/api/v1/user/signin \
  -H "Content-Type: application/json" \
  -c cookies.txt \
  -d '{"email":"user@example.com","password":"secret"}'
```

Fetch the current user (reuses the cookie):

```bash
curl http://localhost:8000/api/v1/user/me -b cookies.txt
```

Request a response in Indonesian (messages are translated by `Accept-Language`):

```bash
curl http://localhost:8000/api/v1/user/me -H "Accept-Language: id"
```

### Response format

Every response uses a consistent envelope.

Success:

```json
{
  "success": true,
  "data": { "id": 1, "email": "user@example.com", "created_at": "..." },
  "meta": null,
  "errors": null
}
```

Paginated success (`meta.pagination`):

```json
{
  "success": true,
  "data": [ { "id": "...", "name": "..." } ],
  "meta": {
    "pagination": { "limit": 10, "page": 1, "sort": "asc", "sort_by": "name", "total_rows": 2, "total_pages": 1 }
  },
  "errors": null
}
```

Error:

```json
{
  "success": false,
  "data": null,
  "meta": null,
  "errors": [
    { "code": "BAD_REQUEST", "message": "Email is already taken", "field": "email" }
  ]
}
```

## Migrations

Migrations are versioned SQL files under `migrations/<driver>/` and run through the migration CLI, exposed via `make`:

| Command                                   | Description                                    |
| ----------------------------------------- | ---------------------------------------------- |
| `make migrate-create NAME=<name>`         | Create a new up/down migration pair            |
| `make migrate-up`                         | Apply all pending migrations                   |
| `make migrate-down`                       | Revert all applied migrations                  |
| `make migrate-version`                    | Show the current migration version             |
| `make migrate-force VERSION=<version>`    | Force set a version (recover from dirty state) |
| `make migrate-drop`                       | Drop everything (irreversible, prompts twice)  |

To revert only the last N migrations, call the CLI directly: `go run cmd/migration/main.go down <N>`.

`migrate-force` and `migrate-drop` are destructive and require interactive confirmation.

Other `make` helpers: `make key-generate` (writes a new `APP_KEY` to `.env`) and `make uuid-v7` (prints a UUID v7).

## Authorization (RBAC)

Access control is modeled with six tables:

```
users ──< user_roles >── roles ──< role_permissions >── permissions >── actions
```

- A **permission** is a `resource` + `action` pair, rendered as `resource.action` (e.g. `permission.view`).
- Guard a route with the `Permission` middleware:

  ```go
  middleware.Permission(
      middleware.PermissionConfig{PermissionAccess: r.PermissionAccess},
      middleware.OnResource("permission", "view"),
  )
  ```

  Pass additional `OnResource(...)` arguments to allow access when the user holds **any** of the listed permissions.
- Permissions are looked up through `IPermissionAccess` and cached in Redis under `user:permissions:<userID>` for 15 minutes. Call `InvalidateUserPermissions` after changing a user's roles.

## Internationalization

Translations live in `lang/<locale>/<group>.json` (currently `en` and `id`) and are embedded into the binary. Keys are addressed as `<group>.<path>`, e.g. `auth.email_taken` or `general.errors.401`.

- The locale is taken from the `Accept-Language` header (falls back to `APP_FALLBACK_LOCALE`).
- Use `facade.Trans(ctx, "auth.token_expired")` in handlers/middleware.
- Placeholders use the `:name` syntax, e.g. `trans.Get("welcome.title", lang.Replace{"app_name": "..."})`.
- To add a language, create a new `lang/<locale>/` folder with the same group files.

## Architecture Notes

- **Bootstrap** (`internal/app/bootstrap.go`) wires repositories, usecases, handlers, middleware, and routes. Add new modules here.
- **Adding a route group** — implement `delivery.IRoute` (a `Setup()` method), then register it with `routeGroup.Register(...)` in the bootstrap.
- **Repository pattern** — each domain exposes an interface plus per-driver implementations selected through a factory (`internal/domain/<name>/factory`). Swap or add a database by implementing the interface and registering it in the factory.
- **Config** — access values with `config.Get[T](key)` or `config.GetOrDefault[T](key, def)` for type-safe reads.
- **Rate limiting** — the `Throttle` middleware uses a Redis-backed sliding window, keyed per route prefix and client IP.
- **Caching** — wrap expensive reads with `cache.GetFromCache[T](ctx, cacheRepo, prefix, key, ttl, fn)`; errors are never cached and cache failures fall back to the underlying function.
- **JSON codec** — Fiber is configured with `sonic.Marshal` / `sonic.Unmarshal` (`internal/app/fiber.go`), replacing the standard `encoding/json`.
- **Error handling** — a global Fiber error handler converts errors into the standard envelope; panics are recovered and logged.

## gRPC (work in progress)

The gRPC scaffold is in place — `GRPC_SERVER_*` config keys, `proto/user/v1/`, `internal/app/grpc.go`, and `tests/grpc` — but the proto definition and server are not implemented yet, and `GRPC_SERVER_ENABLED` defaults to `false`.

## Enhancements Over the Template

This project builds on [canonflow/canonflow-go-backend-template](https://github.com/canonflow/canonflow-go-backend-template) with the following changes and additions:

- **Fiber instead of Gin** — the HTTP layer is built on [Fiber v3](https://gofiber.io/) rather than the template's [Gin](https://gin-gonic.com/) framework.
- **Sonic JSON codec** — swapped the default `encoding/json` for [bytedance/sonic](https://github.com/bytedance/sonic) as Fiber's `JSONEncoder` and `JSONDecoder`.
- **Role-based access control** — roles, actions, and permissions schema with a permission middleware and Redis-cached lookups.
- **Redis-backed rate limiting** — per-route sliding-window throttling (`Throttle` middleware) using Redis as shared storage.
- **Redis cache facade** — generic cache-aside helper for usecases.
- **JWT cookie authentication** — HTTP-only cookies with configurable SameSite, path, domain, secure, and duration settings.
- **i18n** — embedded JSON translations with per-request locale resolution.
- **Migration CLI + make targets** — versioned migrations driven by golang-migrate with `up`, `down [steps]`, `version`, `force`, and guarded `drop` commands.
- **Type-safe config layer** — generic `config.Get[T]` / `config.GetOrDefault[T]` accessors over env variables with sane defaults.
- **Structured, request-scoped logging** — zap logger propagated through context via a request logger middleware.
- **Consistent response envelope** — standardized success/error/pagination shapes, response builder facade, and a normalized error handler.
- **Health endpoint** — JSON for monitoring, HTML for browsers.
- **Graceful shutdown & optional prefork** — signal-aware shutdown with a timeout, and configurable Fiber prefork.

> Note: feature specifics reflect this repository's current state; refer to the upstream template for its baseline.