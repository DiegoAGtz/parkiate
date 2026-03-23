# Parkiate Coding Standards

This document defines the coding standards and architectural guidelines for the Parkiate project. Adherence to these standards ensures consistency, maintainability, and quality across the codebase.

## Repository Structure (Modular Monolith)

Parkiate follows a **Modular Monolith** approach with Bounded Contexts and Hexagonal Architecture (Ports & Adapters).

```text
cmd/
  api/                   # HTTP Server entry point (Wiring & DI)
  worker/                # Background workers entry point
services/
  {context_name}/        # Bounded Context (e.g., identity, parking, booking)
    domain/              # Core Business Logic: Entities, Value Objects, Ports (interfaces)
    application/         # Use Cases: Orchestrates domain logic and ports
    adapter/             # Infrastructure: Repositories (sqlc), Handlers (Gin), External Clients
shared/                  # Cross-cutting concerns
  infrastructure/        # Shared infra (Logger, Config, DB Pool)
  middleware/            # Shared Gin middlewares (Auth, Tracing)
  errors/                # Global domain-to-http error mapping
  types/                 # Shared Value Objects (Money, LatLng)
migrations/              # Database migrations (PostgreSQL)
sqlc/                    # sqlc configuration and shared queries
```

## Core Technologies & Tools

- **Language:** Go 1.26+
- **Database:** PostgreSQL with `sqlc` and `pgx/v5`
- **Migrations:** `golang-migrate/migrate`
- **Dependency Injection:** Manual Constructor Injection (Explicit wiring in `cmd/`)
- **Logging:** Structured logging with `uber-go/zap`
- **Validation:** `go-playground/validator/v10`
- **Data Types:** `google/uuid` for identifiers, `shopspring/decimal` for currency and coordinates.
- **Automation:** `Taskfile` (replaces Makefile)

## Naming Conventions

### Package Naming
- Use lowercase, single-word names (e.g., `identity`, `storage`, `handler`).
- Avoid underscores or camelCase in package names.

### Variable & Struct Naming
- **Variables:** camelCase (e.g., `userID`, `parkingSpot`).
- **Structs:** PascalCase. Exported structs must have a comment.
- **Interfaces (Ports):** Named after their role. Avoid the `I` prefix (e.g., `UserRepository`, `AuthService`) unless necessary for clarity in high-collision areas.

### Hexagonal Layer Naming
- **Domain Models:** Pure Go structs (e.g., `Spot`, `User`).
- **Ports:** Defined in the `domain` layer as interfaces (e.g., `type SpotRepository interface`).
- **Adapters:** Named after their implementation (e.g., `PostgresSpotRepository`, `GinParkingHandler`).
- **Use Cases:** Named after the action (e.g., `RegisterSpotUseCase`, `ProcessPaymentUseCase`).

## Architecture Constraints

1.  **Decoupling:** No direct database access from handlers or use cases. All data access must go through a Repository Port.
2.  **Dependency Inversion:** Interfaces are defined in the `domain` layer; implementations are in the `adapter` layer.
3.  **Encapsulation:** External calls (Maps API, Payment Gateway) must go through a Port interface.
4.  **Data Integrity:** Always use `shopspring/decimal` for financial calculations. Never use float64 for money.
5.  **Manual DI:** Do not use reflection-based DI frameworks. Wire components explicitly in `cmd/api/main.go` or `cmd/worker/main.go`.

## Error Handling

1.  **Domain Errors:** Define specific errors in the `domain` layer (e.g., `ErrSpotNotFound = errors.New("spot not found")`).
2.  **Mapping:** Map domain errors to HTTP status codes in the `adapter` layer or via the `shared/errors` utility.
3.  **Traceability:** Use `fmt.Errorf("context: %w", err)` to wrap errors and maintain the stack trace.

## Validation

All incoming requests (DTOs) must be validated using `go-playground/validator/v10` tags.

```go
type CreateSpotRequest struct {
    Name      string          `json:"name" validate:"required,min=3"`
    Latitude  decimal.Decimal `json:"latitude" validate:"required"`
    Longitude decimal.Decimal `json:"longitude" validate:"required"`
}
```

## Testing Standards

- **Unit Tests:** Located in `src/test/unit/`. Focus on pure business logic (Domain/Application).
- **Integration Tests:** Located in `src/test/integration/`. Use `testcontainers-go` for DB/Redis dependencies.
- **Naming:** Files must end in `_test.go`. Test functions: `TestNameOfFunction`.
- **Strategy:** Every feature or bug fix must include a test.

## Code Format

All code must be formatted and linted before submission.

```bash
task lint    # Runs golangci-lint
task test    # Runs all unit tests
```

## Commit Standards

Follow **Conventional Commits**:
- `feat:` (new feature)
- `fix:` (bug fix)
- `docs:` (documentation)
- `refactor:` (code change that neither fixes a bug nor adds a feature)
- `chore:` (updating tasks, dependencies, etc.)
