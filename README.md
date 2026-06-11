# User Age API

A RESTful API in Go for managing users with `name` and `dob` (date of birth). Age is calculated dynamically from `dob` when fetching users — it is never stored.

## Tech Stack

- [GoFiber](https://gofiber.io/) — HTTP framework
- PostgreSQL + [SQLC](https://sqlc.dev/) — type-safe generated data layer (pgx/v5)
- [golang-migrate](https://github.com/golang-migrate/migrate) — migrations embedded in the binary, applied on startup
- [Uber Zap](https://github.com/uber-go/zap) — structured logging
- [go-playground/validator](https://github.com/go-playground/validator) — request validation

## Project Structure

```
cmd/server/main.go      entrypoint: config → logger → db pool → migrations → routes
config/                 environment-based configuration
db/migrations/          SQL migrations (embedded via go:embed)
db/queries/             SQLC query definitions
db/sqlc/                SQLC generated code
internal/
├── handler/            HTTP handlers (binding, validation, status codes)
├── service/            business logic + age calculation
├── repository/         data access wrapping sqlc queries
├── routes/             route registration
├── middleware/         X-Request-Id injection, request duration logging
├── models/             domain model + request/response DTOs
└── logger/             zap logger constructor
```

## Quick Start (Docker)

Requires Docker with Compose.

```bash
docker compose up --build
```

The API is then available at `http://localhost:8080`. Migrations run automatically on startup.

## Run Locally (without Docker for the app)

Requires Go 1.26+ and a running PostgreSQL.

```bash
# start only the database in Docker
docker compose up -d db

# configure (optional — defaults match the compose db)
cp .env.example .env

# run
go run ./cmd/server
```

### Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | HTTP listen port |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5433/usersdb?sslmode=disable` | PostgreSQL connection string (the compose db maps to host port 5433) |
| `APP_ENV` | `development` | `development` = console logs, otherwise JSON logs |

## API Endpoints

### Create User — `POST /users`

```bash
curl -s -X POST localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name": "Alice", "dob": "1990-05-10"}'
```

`201 Created`

```json
{"id": 1, "name": "Alice", "dob": "1990-05-10"}
```

### Get User — `GET /users/:id`

```bash
curl -s localhost:8080/users/1
```

`200 OK` — `age` computed from `dob` at request time:

```json
{"id": 1, "name": "Alice", "dob": "1990-05-10", "age": 36}
```

### List Users — `GET /users?page=1&limit=10`

Paginated (defaults: `page=1`, `limit=10`, max limit 100).

```bash
curl -s 'localhost:8080/users?page=1&limit=10'
```

`200 OK`

```json
[{"id": 1, "name": "Alice", "dob": "1990-05-10", "age": 36}]
```

### Update User — `PUT /users/:id`

```bash
curl -s -X PUT localhost:8080/users/1 \
  -H 'Content-Type: application/json' \
  -d '{"name": "Alice Updated", "dob": "1991-03-15"}'
```

`200 OK`

```json
{"id": 1, "name": "Alice Updated", "dob": "1991-03-15"}
```

### Delete User — `DELETE /users/:id`

```bash
curl -s -X DELETE localhost:8080/users/1
```

`204 No Content`

### Errors

| Case | Status | Body |
| --- | --- | --- |
| Invalid JSON / failed validation / future or malformed `dob` / bad id | `400` | `{"error": "..."}` |
| User not found | `404` | `{"error": "user not found"}` |
| Unexpected failure | `500` | `{"error": "internal server error"}` |

Every response carries an `X-Request-Id` header (generated if the client doesn't send one), and each request is logged with method, path, status, duration and request id.

## Tests

```bash
go test ./...
```

Includes table-driven unit tests for the age calculation (birthday before/on/after today, leap-day birthdays).

## Regenerating the Data Layer

After changing `db/queries/*.sql` or migrations:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate
```
