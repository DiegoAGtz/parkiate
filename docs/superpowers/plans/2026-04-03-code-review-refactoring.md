# Code Review Refactoring Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fix 13 Critical and Important issues identified during code review — duplicated code, missing error translations, architectural violations, dead code, and infrastructure gaps.

**Architecture:** All changes follow the existing hexagonal architecture. Shared handler helpers go in `shared/handler/`, middleware decoupling uses a local interface, and domain-layer changes stay within their bounded context.

**Tech Stack:** Go 1.22+, Gin, pgx/v5, SQLC, shopspring/decimal, google/uuid

---

### Task 1: Extract shared handler helpers (mustDriverID + errResp)

**Files:**
- Create: `shared/handler/helpers.go`
- Modify: `services/identity/adapter/handler/driver_handler.go`
- Modify: `services/booking/adapter/handler/reservation_handler.go`
- Modify: `services/parking/adapter/handler/parking_handler.go`
- Modify: `services/payment/adapter/handler/payment_handler.go`

- [ ] **Step 1: Create `shared/handler/helpers.go`**

```go
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// MustDriverID extracts the authenticated driver UUID from Gin context.
// Panics only if the auth middleware is missing (programming error).
func MustDriverID(c *gin.Context) uuid.UUID {
	return c.MustGet("driver_id").(uuid.UUID)
}

// ErrResp builds a standardized error response envelope.
func ErrResp(code, message string) gin.H {
	return gin.H{"error": gin.H{"code": code, "message": message}}
}
```

- [ ] **Step 2: Update `services/identity/adapter/handler/driver_handler.go`**

Add import `shared_handler "github.com/diegoagtz/parking/shared/handler"`. Replace all calls to `mustDriverID(c)` with `shared_handler.MustDriverID(c)` and all calls to `errorResponse(...)` with `shared_handler.ErrResp(...)`. Delete the local `mustDriverID` and `errorResponse` functions (lines 182-188).

- [ ] **Step 3: Update `services/booking/adapter/handler/reservation_handler.go`**

Add import `shared_handler "github.com/diegoagtz/parking/shared/handler"`. Replace all calls to `mustDriverID(c)` with `shared_handler.MustDriverID(c)` and all calls to `errResp(...)` with `shared_handler.ErrResp(...)`. Delete the local `mustDriverID` and `errResp` functions (lines 257-263).

- [ ] **Step 4: Update `services/parking/adapter/handler/parking_handler.go`**

Add import `shared_handler "github.com/diegoagtz/parking/shared/handler"`. Replace all calls to `mustDriverID(c)` with `shared_handler.MustDriverID(c)` and all calls to `errResp(...)` with `shared_handler.ErrResp(...)`. Delete the local `mustDriverID` and `errResp` functions (lines 429-435).

- [ ] **Step 5: Update `services/payment/adapter/handler/payment_handler.go`**

Add import `shared_handler "github.com/diegoagtz/parking/shared/handler"`. Replace all calls to `mustDriverID(c)` with `shared_handler.MustDriverID(c)` and all calls to `errResp(...)` with `shared_handler.ErrResp(...)`. Delete the local `mustDriverID` and `errResp` functions (lines 165-171).

- [ ] **Step 6: Verify build**

Run: `go build ./...`
Expected: clean build, no errors

---

### Task 2: Consolidate ReservationVerifier into shared adapter

**Files:**
- Create: `shared/adapter/reservation_verifier.go`
- Modify: `services/parking/adapter/repository/reservation_verifier.go` (delete)
- Modify: `services/payment/adapter/repository/reservation_verifier.go` (delete)
- Modify: `cmd/api/main.go`

- [ ] **Step 1: Create `shared/adapter/reservation_verifier.go`**

```go
package adapter

import (
	"context"
	"errors"

	booking_domain "github.com/diegoagtz/parking/services/booking/domain"
	"github.com/google/uuid"
)

// ErrReservationNotOwned is returned when a reservation does not belong to the given driver.
var ErrReservationNotOwned = errors.New("reservation does not belong to this driver")

// ReservationVerifier verifies reservation ownership by delegating to the booking repository.
// It satisfies both parking domain.ReservationVerifier and payment domain.ReservationVerifier.
type ReservationVerifier struct {
	reservationRepo booking_domain.ReservationRepository
}

func NewReservationVerifier(reservationRepo booking_domain.ReservationRepository) *ReservationVerifier {
	return &ReservationVerifier{reservationRepo: reservationRepo}
}

func (v *ReservationVerifier) VerifyOwnership(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error {
	_, err := v.reservationRepo.FindByIDAndDriverID(ctx, reservationID, driverID)
	if err != nil {
		return ErrReservationNotOwned
	}
	return nil
}
```

- [ ] **Step 2: Delete duplicated files**

Delete `services/parking/adapter/repository/reservation_verifier.go` and `services/payment/adapter/repository/reservation_verifier.go`.

- [ ] **Step 3: Update `cmd/api/main.go`**

Add import `shared_adapter "github.com/diegoagtz/parking/shared/adapter"`. In `buildParkingHandlers`, replace `parking_repo.NewReservationVerifier(reservationRepo)` with `shared_adapter.NewReservationVerifier(reservationRepo)`. In `buildPaymentHandlers`, replace `payment_repo.NewReservationVerifier(reservationRepo)` with `shared_adapter.NewReservationVerifier(reservationRepo)`. Remove `parking_repo` and `payment_repo` imports only if no longer needed (they are still needed for their repository constructors).

- [ ] **Step 4: Update `parking/application/rating_usecase.go`**

Replace uses of the local `ErrReservationNotOwned` sentinel. The `CreateRatingUseCase.Execute` returns `ErrReservationNotOwned` — update it to return `shared_adapter.ErrReservationNotOwned`. Add the import. Similarly update `services/payment/application/charge_payment_usecase.go` to use `shared_adapter.ErrReservationNotOwned` and remove the local declaration (line 25).

- [ ] **Step 5: Update handler error checks**

In `services/parking/adapter/handler/parking_handler.go` (CreateRating error handling, ~line 403), update `errors.Is(err, application.ErrReservationNotOwned)` to `errors.Is(err, shared_adapter.ErrReservationNotOwned)`. In `services/payment/adapter/handler/payment_handler.go` (Charge error handling, ~line 153), update similarly. Add the shared_adapter import to both handler files.

- [ ] **Step 6: Verify build**

Run: `go build ./...`
Expected: clean build, no errors

---

### Task 3: Fix missing pgx.ErrNoRows translation in FindByID

**Files:**
- Modify: `services/booking/adapter/repository/postgres_repository.go:42-49`
- Modify: `services/payment/adapter/repository/postgres_repository.go:58-65`

- [ ] **Step 1: Fix booking repository `FindByID`**

In `services/booking/adapter/repository/postgres_repository.go`, update `FindByID` (line 42) to translate `pgx.ErrNoRows`:

```go
func (r *PostgresReservationRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Reservation, error) {
	row, err := r.queries.GetReservationByID(ctx, types.UUIDToPg(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return toDomainReservation(row.ID, row.DriverID, row.PlateID, row.ParkingSpotID, row.Status, row.TotalPrice, row.CheckIn, row.CheckOut, row.CreatedAt, row.UpdatedAt), nil
}
```

- [ ] **Step 2: Fix payment repository `FindByID`**

In `services/payment/adapter/repository/postgres_repository.go`, update `FindByID` (line 58). Add imports for `"errors"` and `"github.com/jackc/pgx/v5"`. Define a domain-level not-found error or reuse the existing pattern:

```go
func (r *PostgresPaymentMethodRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.PaymentMethod, error) {
	row, err := r.queries.GetPaymentMethodByID(ctx, types.UUIDToPg(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return toDomainPaymentMethod(row.ID, row.DriverID, row.Type, row.ProviderToken, row.LastFour, row.Brand, row.IsDefault, row.CreatedAt, row.UpdatedAt), nil
}
```

Note: `domain.ErrNotFound` may need to be added to `services/payment/domain/`. Check if it exists first. If not, add `var ErrNotFound = errors.New("not found")` to `services/payment/domain/payment.go` or `services/payment/domain/ports.go`.

- [ ] **Step 3: Verify build**

Run: `go build ./...`
Expected: clean build, no errors

---

### Task 4: Fix ChargePaymentInput.Amount float64 → string

**Files:**
- Modify: `services/payment/application/charge_payment_usecase.go:16-23,45`

- [ ] **Step 1: Update the DTO and use case**

In `services/payment/application/charge_payment_usecase.go`, change `Amount` from `float64` to `string` and update the parsing:

```go
type ChargePaymentInput struct {
	ReservationID   uuid.UUID  `json:"reservationId" binding:"required"`
	Amount          string     `json:"amount" binding:"required"`
	Currency        string     `json:"currency" binding:"required"`
	Method          string     `json:"method" binding:"required"`
	PaymentMethodID *uuid.UUID `json:"paymentMethodId"`
	WalletToken     *string    `json:"walletToken"`
}
```

In the `Execute` method, replace `decimal.NewFromFloat(input.Amount)` with parsing from string:

```go
amount, err := decimal.NewFromString(input.Amount)
if err != nil || amount.LessThanOrEqual(decimal.Zero) {
	return nil, fmt.Errorf("charge payment: invalid amount")
}

payment := &domain.Payment{
	// ...
	Amount: types.NewMoney(amount),
	// ...
}
```

- [ ] **Step 2: Remove unused `ErrInvalidPaymentMethod` sentinel**

Delete line 14: `var ErrInvalidPaymentMethod = errors.New("invalid payment method type")`.

- [ ] **Step 3: Verify build**

Run: `go build ./...`
Expected: clean build, no errors

---

### Task 5: Fix unique-constraint detection in CreateVehicleUseCase

**Files:**
- Modify: `services/identity/domain/plate.go` (add error sentinel)
- Modify: `services/identity/adapter/repository/postgres_repository.go` (translate constraint)
- Modify: `services/identity/application/create_vehicle_usecase.go` (use domain error)

- [ ] **Step 1: Add domain sentinel error**

In `services/identity/domain/plate.go`, add:

```go
import "errors"

// ErrDuplicatePlate is returned when a plate number already exists for a driver.
var ErrDuplicatePlate = errors.New("duplicate plate number")
```

- [ ] **Step 2: Translate constraint error in repository**

In `services/identity/adapter/repository/postgres_repository.go`, update `PostgresPlateRepository.Create` to detect the pg unique violation:

```go
import (
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *PostgresPlateRepository) Create(ctx context.Context, p *domain.Plate) error {
	_, err := r.queries.CreateDriverPlate(ctx, db.CreateDriverPlateParams{
		DriverID:    types.UUIDToPg(p.DriverID),
		PlateNumber: p.PlateNumber,
		IsDefault:   p.IsDefault,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrDuplicatePlate
		}
		return err
	}
	return nil
}
```

Add `"errors"` to the existing import block if not already present.

- [ ] **Step 3: Simplify use case**

In `services/identity/application/create_vehicle_usecase.go`, replace the `strings.Contains` check with a proper `errors.Is` check:

```go
func (uc *CreateVehicleUseCase) Execute(ctx context.Context, driverID uuid.UUID, input CreateVehicleInput) (*domain.Plate, error) {
	plate := &domain.Plate{
		ID:          uuid.New(),
		DriverID:    driverID,
		PlateNumber: strings.ToUpper(strings.TrimSpace(input.Plate)),
		IsDefault:   input.IsDefault,
	}

	if err := uc.plateRepo.Create(ctx, plate); err != nil {
		if errors.Is(err, domain.ErrDuplicatePlate) {
			return nil, ErrPlateAlreadyRegistered
		}
		return nil, fmt.Errorf("create vehicle: %w", err)
	}

	return plate, nil
}
```

Add `"errors"` import, remove the `"strings"` import if no longer needed (note: `strings.ToUpper` and `strings.TrimSpace` are still used, so keep it).

- [ ] **Step 4: Verify build**

Run: `go build ./...`
Expected: clean build, no errors

---

### Task 6: Decouple AuthMiddleware from concrete ProvisionDriverUseCase

**Files:**
- Modify: `shared/middleware/auth.go`
- Modify: `cmd/api/main.go`

- [ ] **Step 1: Define interface in middleware package**

In `shared/middleware/auth.go`, replace the concrete import with a local interface:

```go
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/diegoagtz/parking/shared/infrastructure"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// DriverProvisioner resolves external auth claims to an internal driver identity.
type DriverProvisioner interface {
	Execute(ctx context.Context, input ProvisionDriverInput) (*ProvisionedDriver, error)
}

// ProvisionDriverInput holds the claims needed to provision a driver.
type ProvisionDriverInput struct {
	ExternalAuthID string
	Name           string
	Email          string
}

// ProvisionedDriver holds the result of provisioning — only the ID is needed by the middleware.
type ProvisionedDriver struct {
	ID uuid.UUID
}

// AuthMiddleware validates external auth provider JWTs and resolves the caller to an internal driver ID.
// If the driver does not yet exist, it is auto-provisioned from the token claims.
func AuthMiddleware(validator *infrastructure.TokenValidator, provisioner DriverProvisioner) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			return
		}

		claims, err := validator.ValidateToken(c.Request.Context(), parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		driver, err := provisioner.Execute(c.Request.Context(), ProvisionDriverInput{
			ExternalAuthID: claims.ExternalAuthID,
			Name:           claims.Name,
			Email:          claims.Email,
		})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve driver identity"})
			return
		}

		c.Set("driver_id", driver.ID)
		c.Set("roles", claims.Roles)
		c.Next()
	}
}
```

- [ ] **Step 2: Create adapter in identity to satisfy the interface**

In `services/identity/adapter/handler/provision_adapter.go`:

```go
package handler

import (
	"context"

	"github.com/diegoagtz/parking/services/identity/application"
	"github.com/diegoagtz/parking/shared/middleware"
)

// ProvisionDriverAdapter adapts the identity use case to the middleware's DriverProvisioner interface.
type ProvisionDriverAdapter struct {
	uc *application.ProvisionDriverUseCase
}

func NewProvisionDriverAdapter(uc *application.ProvisionDriverUseCase) *ProvisionDriverAdapter {
	return &ProvisionDriverAdapter{uc: uc}
}

func (a *ProvisionDriverAdapter) Execute(ctx context.Context, input middleware.ProvisionDriverInput) (*middleware.ProvisionedDriver, error) {
	driver, err := a.uc.Execute(ctx, application.ProvisionDriverInput{
		ExternalAuthID: input.ExternalAuthID,
		Name:           input.Name,
		Email:          input.Email,
	})
	if err != nil {
		return nil, err
	}
	return &middleware.ProvisionedDriver{ID: driver.ID}, nil
}
```

- [ ] **Step 3: Update `cmd/api/main.go`**

In `main()`, replace:
```go
protected.Use(middleware.AuthMiddleware(tokenValidator, provisionUC))
```
with:
```go
provisionAdapter := identity_handler.NewProvisionDriverAdapter(provisionUC)
protected.Use(middleware.AuthMiddleware(tokenValidator, provisionAdapter))
```

Update `setupRouter` signature: change `provisionUC *identity_app.ProvisionDriverUseCase` to `provisioner middleware.DriverProvisioner`. Update the call site in `main()` to pass `provisionAdapter` instead of `provisionUC`. Remove the `identity_app` import from the `setupRouter` function signature (it's still used in builder functions).

- [ ] **Step 4: Verify build**

Run: `go build ./...`
Expected: clean build, no errors

---

### Task 7: Remove dead code (IsSpotAvailable, UpdatePreferences)

**Files:**
- Modify: `services/booking/domain/ports.go:30` (remove `IsSpotAvailable`)
- Modify: `services/booking/adapter/repository/spot_provider.go:28-34` (remove method)
- Modify: `services/identity/domain/ports.go:25` (remove `UpdatePreferences`)
- Modify: `services/identity/adapter/repository/postgres_repository.go:111-116` (remove method)

- [ ] **Step 1: Remove `IsSpotAvailable` from booking domain port**

In `services/booking/domain/ports.go`, change `SpotPriceProvider` to:

```go
// SpotPriceProvider is a port to fetch spot details needed for booking
type SpotPriceProvider interface {
	GetSpotPrice(ctx context.Context, spotID uuid.UUID) (types.Money, error)
}
```

- [ ] **Step 2: Remove `IsSpotAvailable` from spot_provider adapter**

In `services/booking/adapter/repository/spot_provider.go`, delete the `IsSpotAvailable` method (lines 28-34).

- [ ] **Step 3: Remove `UpdatePreferences` from identity domain port**

In `services/identity/domain/ports.go`, remove `UpdatePreferences` from `DriverRepository`:

```go
type DriverRepository interface {
	Create(ctx context.Context, driver *Driver) error
	FindByExternalAuthID(ctx context.Context, externalAuthID string) (*Driver, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Driver, error)
	UpdateProfile(ctx context.Context, driverID uuid.UUID, name *string, phone *string) (*Driver, error)
}
```

- [ ] **Step 4: Remove `UpdatePreferences` from identity repository**

In `services/identity/adapter/repository/postgres_repository.go`, delete the `UpdatePreferences` method (lines 111-116).

- [ ] **Step 5: Verify build**

Run: `go build ./...`
Expected: clean build, no errors

---

### Task 8: Allow cancellation of confirmed reservations

**Files:**
- Modify: `services/booking/application/cancel_reservation_usecase.go`
- Modify: `services/booking/application/cancel_reservation_usecase_test.go`

- [ ] **Step 1: Update the cancel use case**

In `services/booking/application/cancel_reservation_usecase.go`, update the error message and status check:

```go
var ErrReservationNotCancellable = errors.New("only pending or confirmed reservations can be cancelled")

func (uc *CancelReservationUseCase) Execute(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error {
	reservation, err := uc.reservationRepo.FindByIDAndDriverID(ctx, reservationID, driverID)
	if err != nil {
		return fmt.Errorf("cancel reservation: find: %w", err)
	}

	if reservation.Status != domain.ReservationStatusPending && reservation.Status != domain.ReservationStatusConfirmed {
		return ErrReservationNotCancellable
	}

	if err = uc.reservationRepo.UpdateStatus(ctx, reservationID, domain.ReservationStatusCancelled); err != nil {
		return fmt.Errorf("cancel reservation: update status: %w", err)
	}
	return nil
}
```

- [ ] **Step 2: Update the tests**

In `services/booking/application/cancel_reservation_usecase_test.go`:

- Update test case "confirmed reservation is not cancellable" → rename to "success: confirmed reservation is cancelled" and change `wantErr` to `nil`.
- Add a new test case for "completed reservation is not cancellable" (already exists, keep it).
- Add a test for confirmed reservation calling UpdateStatus:

```go
func TestCancelReservationUseCase_CancelsConfirmedReservation(t *testing.T) {
	reservationID := uuid.New()
	driverID := uuid.New()

	var capturedStatus domain.ReservationStatus
	repo := &stubReservationRepo{
		findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
			return &domain.Reservation{ID: reservationID, DriverID: driverID, Status: domain.ReservationStatusConfirmed}, nil
		},
		updateStatusFn: func(_ context.Context, _ uuid.UUID, status domain.ReservationStatus) error {
			capturedStatus = status
			return nil
		},
	}

	uc := NewCancelReservationUseCase(repo)
	if err := uc.Execute(context.Background(), reservationID, driverID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if capturedStatus != domain.ReservationStatusCancelled {
		t.Errorf("expected cancelled status, got %v", capturedStatus)
	}
}
```

- [ ] **Step 3: Run the tests**

Run: `go test -run TestCancelReservation ./services/booking/application/... -v`
Expected: all tests pass

---

### Task 9: Add graceful shutdown to the server

**Files:**
- Modify: `cmd/api/main.go:79-87`

- [ ] **Step 1: Add signal handling and graceful shutdown**

In `cmd/api/main.go`, replace the server start block with:

```go
import (
	"os"
	"os/signal"
	"syscall"
	"time"
)

// In main(), replace the srv.ListenAndServe() block:
srv := &http.Server{
	Addr:    addr,
	Handler: router,
}

go func() {
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("listen: %s\n", err)
	}
}()

quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit
logger.Info("shutting down server...")

shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

if err := srv.Shutdown(shutdownCtx); err != nil {
	logger.Fatalf("server forced to shutdown: %v", err)
}

logger.Info("server exited")
```

- [ ] **Step 2: Verify build**

Run: `go build ./...`
Expected: clean build, no errors

---

### Task 10: Replace gin.Default() with gin.New() + explicit middleware

**Files:**
- Modify: `cmd/api/main.go:166`

- [ ] **Step 1: Replace gin.Default() with gin.New()**

In `cmd/api/main.go`, in `setupRouter`, replace:

```go
router := gin.Default()
```

with:

```go
router := gin.New()
router.Use(gin.Recovery())
```

This removes Gin's built-in Logger middleware (which duplicates the project's zap logger) while keeping the Recovery middleware for panic handling.

- [ ] **Step 2: Verify build**

Run: `go build ./...`
Expected: clean build, no errors

---

### Task 11: Run full test suite

- [ ] **Step 1: Run all unit tests**

Run: `go test -race ./...`
Expected: all tests pass

- [ ] **Step 2: Run linter**

Run: `task lint` (or `golangci-lint run ./...`)
Expected: no new lint errors
