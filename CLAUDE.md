# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

All commands use [Task](https://taskfile.dev) (see `Taskfile.yml`):

```bash
task init              # One-time setup: docker up → db create → migrate → build
task init:seeded       # Same as init, then seeds dummy data
task dev:api           # Start API with hot reload (Air inside Docker)
task build             # Build api and worker binaries to bin/
task fmt               # Format Go code with gofmt
task lint              # Run golangci-lint
task test              # Run unit tests with -race and coverage
task test:integration  # Run integration tests (build tag: integration)
task sqlc              # Regenerate Go code from SQL queries
task migrate:up        # Apply pending migrations
task migrate:down      # Rollback one migration
task migrate:create name=<name>  # Create new migration files
task db:seed           # Populate DB with dummy data (cmd/seed/main.go)
task db:cli            # Open psql shell
```

To run a single test:
```bash
go test -run TestFunctionName ./services/booking/application/...
```

## Architecture

**Modular Monolith + Hexagonal (Ports & Adapters).** Four bounded contexts live under `services/`:

| Context | Path | Responsibility |
|---------|------|----------------|
| Identity | `services/identity/` | Users, Drivers, JWT auth |
| Parking | `services/parking/` | Facility discovery, spot listings |
| Booking | `services/booking/` | Reservation lifecycle, pricing |
| Payment | `services/payment/` | Payment method tokens |

Each context follows a strict three-layer layout:
```
services/{context}/
  domain/       ← Entities, value objects, port interfaces (UserRepository, etc.)
  application/  ← Use cases (orchestrate domain + ports)
  adapter/
    handler/    ← Gin HTTP handlers (inbound adapter)
    repository/ ← SQLC-backed implementations of domain ports (outbound adapter)
```

**Dependency direction:** handlers → use cases → domain ports ← repositories. No layer skips another.

**Cross-context dependency:** Booking accesses Parking data via a `SpotProvider` adapter that wraps `parking_domain.ParkingRepository` — it does not import the parking application layer. This is the only sanctioned cross-context coupling.

**Module path:** `github.com/diegoagtz/parking`

### Dependency Injection

All components are wired manually by constructor injection in `cmd/api/main.go`. There is no reflection-based DI framework. Follow the existing pattern: create repository → create use case → create handler → register routes.

### Database Access

- **SQLC** generates typesafe Go from SQL in `sqlc/queries/`. Run `task sqlc` after changing queries or the schema.
- Generated code lands in `services/shared/adapter/storage/postgres/db/` (package `db`).
- Repositories wrap the `db.Querier` interface; use cases never touch the DB directly.
- Use `shopspring/decimal.Decimal` (via `shared/types.Money` and `shared/types.LatLng`) for all monetary values and coordinates — never `float64`.

### Tests

- Unit tests: co-located next to source files, e.g. `services/booking/application/create_reservation_usecase_test.go`
- Integration tests: co-located with build tag `integration`, e.g. `services/.../adapter/repository/postgres_repository_test.go`

## Key Conventions (from CODING_STYLE.md)

- **Interfaces (ports)** live in `domain/`, named by role without an `I` prefix (`UserRepository`, not `IUserRepository`).
- **Use cases** are named after their action (`CreateReservationUseCase`).
- **Error handling:** define domain errors in `domain/`, wrap with `fmt.Errorf("context: %w", err)`, map to HTTP codes only in the adapter layer.
- **DTO validation** uses `go-playground/validator/v10` struct tags.
- **Commits** follow Conventional Commits (`feat:`, `fix:`, `refactor:`, `chore:`, `docs:`).

## Shared Infrastructure

| Component | Path | Purpose |
|-----------|------|---------|
| Config | `shared/infrastructure/config.go` | Env vars via `caarlos0/env`, loads `.env` |
| Logger | `shared/infrastructure/logger.go` | `zap.SugaredLogger`; JSON in prod, colored in dev |
| JWT | `shared/infrastructure/jwt.go` | HS256 token generation and validation |
| Auth middleware | `shared/middleware/auth.go` | Extracts Bearer token, sets `user_id` in Gin context |
| Types | `shared/types/` | `Money` (decimal.Decimal) and `LatLng` value objects |

## Domain Language

Key terms to use in code and commits:
- **Driver** — the person searching for and booking parking
- **Parking** (not "parking lot") — a physical facility
- **Spot** — a single bookable space within a Parking
- **Reservation** (not "booking") — the confirmed contract; statuses: `pending → confirmed → completed/cancelled`
- **Plate** — a vehicle license plate associated with a Driver
- **Amenity** — a chargeable add-on feature of a Spot (e.g., EV Charging)
