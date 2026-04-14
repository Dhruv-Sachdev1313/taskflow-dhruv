# TaskFlow

A task management REST API built with Go, PostgreSQL, and Docker. Supports user authentication (JWT), project management, and task tracking with role-based access control.

## Tech Stack

- **Language:** Go 1.26
- **Framework:** [Echo v4](https://echo.labstack.com/) (HTTP router + middleware)
- **Database:** PostgreSQL
- **Migrations:** [Goose](https://github.com/pressly/goose) (embedded SQL, runs on startup)
- **Auth:** JWT (HS256, 24h expiry) + bcrypt (cost 12)
- **Logging:** `log/slog` (structured)
- **Containerisation:** Docker (multi-stage) + Docker Compose

## Architecture Decisions

| Decision | Rationale |
|---|---|
| **Echo over net/http** | Built-in route groups, middleware chaining, and parameter binding reduce boilerplate while staying close to stdlib. |
| **Raw SQL over ORM** | Full control over queries; no hidden N+1s or magic. Parameterised queries prevent SQL injection. |
| **Embedded migrations** | `go:embed` bakes SQL files into the binary — no extra files to ship in the container. Goose runs automatically on startup. |
| **Handler / Middleware / Models separation** | Each package has a single concern: models are pure data types, middleware handles cross-cutting auth, handlers own business logic. |
| **Flat handler pattern** | Handlers receive `*sql.DB` directly instead of a repository layer. For an app this size the extra abstraction adds cost without benefit. A repository layer would be the first refactor if the codebase grew. |
| **Dynamic UPDATE builder for PATCH** | Only supplied fields are updated; avoids overwriting NULLs and keeps PATCH semantics correct. |
| **JWT secret in .env** | Never hardcoded. Loaded via `godotenv` + config struct. |

## Running Locally

```bash
git clone https://github.com/Dhruv-Sachdev1313/taskflow-Dhruv.git
cd taskflow-Dhruv
cp .env.example .env   # edit JWT_SECRET and DB creds if desired
docker compose up --build
# API available at http://localhost:8080
```

> Requires Docker and Docker Compose. No other tools needed.

## Running Migrations

Migrations run **automatically** when the API container starts. No manual steps required.

Migration files live in `internal/database/migrations/` and are embedded into the binary at compile time.

To add a new migration:

```bash
# create a new file following the naming convention
touch internal/database/migrations/00003_add_something.sql
```

## Test Credentials

The seed migration creates a test user:

```
Email:    test@example.com
Password: password123
```

It also creates 1 project ("Demo Project") and 3 tasks with different statuses.

## API Reference

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/auth/register` | Register a new user |
| POST | `/auth/login` | Login and receive JWT |

**Register**
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","password":"secret123"}'
```
```json
{ "token": "eyJhbGciOiJIUzI1NiIs..." }
```

**Login**
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```
```json
{ "token": "eyJhbGciOiJIUzI1NiIs..." }
```

### Projects (requires `Authorization: Bearer <token>`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/projects` | List projects (owned or assigned tasks) |
| POST | `/projects` | Create project |
| GET | `/projects/:id` | Get project with tasks |
| PATCH | `/projects/:id` | Update name/description (owner only) |
| DELETE | `/projects/:id` | Delete project + tasks (owner only) |
| GET | `/projects/:id/stats` | Task counts by status and assignee |

**List projects** (supports `?page=` and `?limit=`)
```bash
curl http://localhost:8080/projects -H "Authorization: Bearer $TOKEN"
```

**Create project**
```bash
curl -X POST http://localhost:8080/projects \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"My Project","description":"optional desc"}'
```

### Tasks (requires `Authorization: Bearer <token>`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/projects/:id/tasks` | List tasks (supports `?status=`, `?assignee=`, `?page=`, `?limit=`) |
| POST | `/projects/:id/tasks` | Create task |
| PATCH | `/tasks/:id` | Update task fields |
| DELETE | `/tasks/:id` | Delete task (creator or project owner) |

**Create task**
```bash
curl -X POST http://localhost:8080/projects/<project-id>/tasks \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"New task","status":"todo","priority":"high"}'
```

**Update task**
```bash
curl -X PATCH http://localhost:8080/tasks/<task-id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status":"done"}'
```

### Error Responses

**Validation error (400)**
```json
{ "error": "validation failed", "fields": { "email": "is required" } }
```

**Unauthenticated (401)**
```json
{ "error": "missing authorization header" }
```

**Forbidden (403)**
```json
{ "error": "only the project owner can delete this project" }
```

**Not found (404)**
```json
{ "error": "not found" }
```

## Project Structure

```
cmd/api/main.go              # Entry point, graceful shutdown
internal/
  configs/configs.go          # Env-based configuration
  database/
    database.go               # DB connection pool + health check
    migrate.go                # Goose embedded migrations
    migrations/               # SQL migration files
  handler/
    auth.go                   # Register + Login
    project.go                # Projects CRUD + Stats
    task.go                   # Tasks CRUD
    helpers.go                # Shared utilities
  middleware/
    jwt.go                    # JWT Bearer auth middleware
  models/
    user.go                   # User + auth request/response types
    project.go                # Project types
    task.go                   # Task types
    common.go                 # Pagination, error envelope
  server/
    server.go                 # HTTP server setup
    routes.go                 # Route registration + wiring
```

## Makefile

```bash
make all          # Build + test
make build        # Build binary
make run          # Run locally
make test         # Run tests
make itest        # Integration tests (requires Docker for testcontainers)
make docker-run   # docker compose up --build
make docker-down  # docker compose down
make watch        # Live reload with air
make clean        # Remove binary
```

## What I'd Do With More Time

- **Repository layer:** Extract SQL queries into a repository interface for testability and cleaner separation.
- **Integration tests:** Add tests for auth, project, and task endpoints using testcontainers.
- **Request ID middleware:** Propagate a unique request ID through logs for tracing.
- **Rate limiting:** Add rate limiting on auth endpoints to prevent brute-force attacks.
- **Refresh tokens:** Implement a refresh token flow instead of single long-lived JWTs.
- **OpenAPI spec:** Generate Swagger docs from annotations or maintain an `openapi.yaml`.
- **CI/CD pipeline:** GitHub Actions for lint, test, build, and push Docker image.
- **Database connection pooling tuning:** Configure max open/idle connections based on load testing.
- **Input sanitisation:** More thorough validation (email format, UUID format on path params).
- **Soft deletes:** Use `deleted_at` instead of hard deletes on tasks/projects.
