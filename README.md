# URL shortener

a URL shortener service that converts a long url to a short 6 character url

- **Shorten**: turn a long URL into a 6-character code
- **Redirect**: send visitors from the short code to the original URL
- **Persistence**: links stored in PostgreSQL
- **Auth**: signup and login with JWT; each user manages their own links
- **Caching**: Redis cache-aside for fast redirects



## Architecture

Requests come in through the HTTP handlers, which validate input and call the store. The store decides where data lives: Redis for hot lookups, PostgreSQL as the permanent record.

Client → Handler → Store → Redis (cache) → PostgreSQL (database)

When someone opens a short link, the app checks Redis first. If the code isn't there, it reads PostgreSQL, saves the result in Redis for 24 hours, and then redirects the user. The next visit to the same link skips the database.

## Project Layout

- `cmd/url-shortener/`: entry point, wires everything together
- `internal/handler/`: HTTP handlers and middleware
- `internal/store/`: database and Redis access
- `internal/auth/`: password hashing and JWT
- `internal/models/`: request and response structs
- `pkg/codegen/`: short code generation
- `pkg/validation/`: URL validation

## Prerequisites

- **Docker** and **Docker Compose**, to run the app, PostgreSQL, and Redis
- **Go 1.26** or newer, to run the tests (the version is set in `go.mod`)

## Quick Start


### 1. Create a `.env` file in the project root

```env
DB_PASSWORD=choose_a_db_password
JWT_SECRET=choose_a_long_random_string
```

Don't commit this file. Your `.gitignore` already lists `.env`.

### 2. Start the stack

```bash
docker compose up --build
```

This starts three containers: the app on port `8080`, PostgreSQL 17 with the schema loaded from `schema.sql`, and Redis.

### 3. Check it's running

```bash
curl -i -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"Test12345!"}'
```

A `201 Created` response with an `access_token` means the app and database are working.

## API

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| POST | `/api/v1/auth/signup` | No | Create account, returns JWT |
| POST | `/api/v1/auth/login` | No | Log in, returns JWT |
| POST | `/api/v1/shorten` | Yes | Shorten a URL |
| GET | `/api/v1/redirect/{code}` | No | Redirect to original URL |
| GET | `/api/v1/links?limit=10&offset=0` | Yes | List your links |
| DELETE | `/api/v1/links/{code}` | Yes | Delete one of your links |

## Running Tests

Unit tests use fakes for the database and handler layers, so they run without Docker:

```bash
go test ./...
```

One package at a time:

```bash
go test -v ./internal/auth/
go test -v ./internal/handler/
go test -v ./internal/store/
go test -v ./pkg/codegen/
```

The store tests use `sqlmock` and `miniredis`, so they don't need a running Postgres or Redis.