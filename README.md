# URL Shortener

A URL shortening service built in Go with Clean Architecture and TDD.

## Features

- Shorten URLs with optional expiration
- Redirect via short code with click tracking
- Redis cache layer (Decorator Pattern)
- PostgreSQL persistence
- Automatic database migrations on startup

## Architecture

```
cmd/api/              → Composition Root (main.go)
internal/
  domain/             → Entity, Repository interface, Domain errors
  usecase/            → Business rules (ShortenURL, ResolveURL)
  handler/            → HTTP handlers (Chi router)
  repository/
    postgres/         → PostgreSQL implementation (pgx v5)
    redis/            → Cache decorator (go-redis v9)
  infra/              → URL validation (HTTP HEAD request)
migrations/           → SQL migrations (golang-migrate)
```

### Layer dependencies

```
handler → usecase → domain ← repository
                  ↑
               infra
```

No layer imports from an outer layer. All dependencies point inward via interfaces.

## Design Decisions

**Decorator Pattern for cache** — `CacheLinkRepository` wraps `domain.LinkRepository`, so Redis is transparent to the use cases. Swapping or removing the cache requires no changes to business logic.

**URL validation via HTTP HEAD** — Uses `HEAD` instead of `GET` to check if a URL is reachable without downloading the response body. Returns `ErrLinkInvalid` for 4xx/5xx responses.

**Cache as best-effort** — A Redis write failure on `Save` is logged but does not fail the operation. The source of truth is PostgreSQL.

**Short code generation** — Uses `crypto/rand` + `base64.URLEncoding` truncated to 8 characters. Cryptographically random, no sequential IDs that could be enumerated.

**No authentication on routes** — Read/delete endpoints were intentionally omitted. Without authentication, exposing `GET /links` or `DELETE /links/{code}` would be a security risk.

## API Routes

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/link` | Create a shortened URL |
| `GET` | `/link/{shortCode}` | Redirect to original URL |
| `GET` | `/healthcheck` | Health check |

### POST /link

**Request**
```json
{ "url": "https://example.com" }
```

**Response** `201 Created`
```json
{
  "Id": "206bbd67-40d9-43c7-a1a4-b122077d41d2",
  "URL": "https://example.com",
  "ShortCode": "K5AA_Gm-",
  "Clicks": 0,
  "CreatedAt": "2026-07-14T18:10:18Z",
  "ExpiredAt": "0001-01-01T00:00:00Z"
}
```

**Error responses**
- `400` — missing or malformed body
- `422` — URL is unreachable or invalid
- `500` — internal error

### GET /link/{shortCode}

Redirects to the original URL with `301 Moved Permanently`.

- `404` — short code not found or link expired
- `500` — internal error

## Running Locally

### Prerequisites

- Docker and Docker Compose

### Setup

1. Clone the repository:
```bash
git clone https://github.com/andretop97/url_shortener.git
cd url_shortener
```

2. Create a `.env` file:
```env
DATABASE_URL=postgresql://url_shortener:password@postgres:5432/url_shortener?sslmode=disable
REDIS_ADDR=redis:6379
PORT=3000
MIGRATION_DIR=file:///migrations
POSTGRESQL_USERNAME=url_shortener
POSTGRESQL_PASSWORD=password
POSTGRESQL_DATABASE=url_shortener
```

3. Start the services:
```bash
docker compose up --build
```

The application will be available at `http://localhost:3000`. Migrations run automatically on startup.

### Running Tests

```bash
go test ./...
```

Integration tests use [testcontainers-go](https://golang.testcontainers.org) — Docker must be running.

## Tech Stack

| | |
|---|---|
| Language | Go 1.26 |
| Router | Chi v5 |
| Database | PostgreSQL 18 (pgx v5) |
| Cache | Redis 7.2 (go-redis v9) |
| Migrations | golang-migrate |
| Tests | testify + testcontainers-go |
| Container | Docker (multi-stage build) |
| CI | GitHub Actions |
