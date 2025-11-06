# Go Hiring Challenge

This repository contains a Go application for managing products, their prices and categories. The codebase has been refactored to follow a Hexagonal Architecture (Ports & Adapters) with DDD-inspired layering for maintainability and testability.

## Project Structure

- `cmd/`
  - `server/main.go`: HTTP server wiring (composition root). Wires adapters, use cases, and routes.
  - `seed/main.go`: Executes SQL migrations/seed scripts from `sql/`.
- `internal/`
  - `catalog/`
    - `domain/`: Entities, value objects, and domain errors.
    - `app/`: Use cases (application layer) and ports. Contains `//go:generate` directives for mocks.
    - `adapters/`
      - `db/`: GORM repositories (driven adapters) for products and categories.
      - `cache/`: Read-through caching decorators for repositories.
      - `http/`: HTTP handlers (driving adapters) for catalog, product details, and categories endpoints.
  - `platform/`
    - `api/`: HTTP response helpers (OK, Created, Error) used by handlers.
    - `cache/`: Cache abstraction and in-memory implementation.
    - `database/`: Postgres GORM initialization helpers.
- `sql/`: Database DDL/DML executed by the seeder.
- `models/`: Legacy models kept for reference.
- `app/`: Legacy folder (pre-refactor). Its files are excluded from builds via `//go:build oldapp` tags and can be deleted if desired.

## Endpoints

- GET `/catalog`
  - Query params:
    - `offset` (default 0)
    - `limit` (default 10, min 1, max 100)
    - `category` (filter by category code)
    - `price_lt` (decimal, filter by price less than)
  - Response: `{ products: [...], total: <int> }` including category info per product.

- GET `/catalog/{code}`
  - Returns product details including variants. Variants inherit the product price if variant price is missing. Includes the product's category.

- GET `/categories`
  - Returns all categories.

- POST `/categories`
  - Accepts JSON body for category creation: `{ code: string, name: string }`.

## Running locally

Prerequisites:
- Go toolchain
- Docker (for Postgres via `docker compose`)

Environment:
- Copy `.env` (or create one) with at least:
  - `HTTP_PORT=8080`
  - `POSTGRES_USER=postgres`
  - `POSTGRES_PASSWORD=postgres`
  - `POSTGRES_DB=products`
  - `POSTGRES_PORT=5432`
  - `POSTGRES_SQL_DIR=./sql`

Useful Make targets:
- `make tidy` — install and vendor dependencies.
- `make docker-up` — start Postgres using Docker.
- `make seed` — WARNING: destroys and recreates tables, then seeds the DB.
- `make run` — start the HTTP server.
- `make test` — generates mocks and runs the test suite with coverage.
- `make docker-down` — stop containers.

On Windows, if `-race` requires cgo, either set `CGO_ENABLED=1` before running tests or remove the flag temporarily.

## Mocks generation

We use `mockgen` via `go generate` to create interface mocks for unit tests.
- Install mockgen once:

```cmd
go install github.com/golang/mock/mockgen@v1.6.0
```

- Generate mocks explicitly:

```cmd
make mocks
```

- Or simply run tests; the `make test` target runs `go generate ./...` before `go test`:

```cmd
make test
```

Mock sources:
- `internal/catalog/app/ports.go` contains `//go:generate mockgen ...` to generate `internal/catalog/app/mocks/usecases_mock.go`.

## Seeding the database

1. Start infrastructure:

```cmd
make docker-up
```

2. Seed Postgres tables/data from `sql/`:

```cmd
make seed
```

3. Run the API:

```cmd
make run
```

## Notes on the refactor

- Response helpers moved to `internal/platform/api` and are reused by all HTTP handlers.
- Database initialization moved to `internal/platform/database` and is used by `cmd/server` and `cmd/seed`.
- Legacy code under `app/` was retired and replaced by hexagonal adapters under `internal/catalog/adapters`.
- Unit tests cover handlers, use cases, and the shared API response helpers.

Follow up for the assignemnt here: [ASSIGNMENT.md](ASSIGNMENT.md)
