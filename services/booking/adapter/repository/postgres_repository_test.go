//go:build integration

package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// setupTestDB starts a PostgreSQL container with migrations applied.
// Returns a connection pool and a cleanup function.
func setupTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()

	ctx := context.Background()

	container, err := tcpostgres.Run(ctx,
		"postgres:18.0",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.WithOrderedInitScripts(
			"../../../../migrations/000001_initial_schema.up.sql",
			"../../../../migrations/000002_schema_corrections.up.sql",
		),
	)
	if err != nil {
		t.Fatalf("failed to start postgres container: %v", err)
	}

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	cleanup := func() {
		pool.Close()
		if err := container.Terminate(ctx); err != nil {
			t.Logf("failed to terminate container: %v", err)
		}
	}

	return pool, cleanup
}

// seedTestData inserts the minimal data needed for reservation tests:
// user → driver → parking → spot → plate
// Returns IDs for use in test assertions.
type testFixtures struct {
	driverID uuid.UUID
	spotID   uuid.UUID
	plateID  uuid.UUID
}

func seedTestData(t *testing.T, pool *pgxpool.Pool) testFixtures {
	t.Helper()
	ctx := context.Background()

	var userID uuid.UUID
	err := pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash) VALUES ('Test User', 'test@example.com', 'hash')
		RETURNING id
	`).Scan(&userID)
	if err != nil {
		t.Fatalf("failed to insert user: %v", err)
	}

	var driverID uuid.UUID
	err = pool.QueryRow(ctx, `
		INSERT INTO drivers (user_id, name, email) VALUES ($1, 'Test Driver', 'test@example.com')
		RETURNING id
	`, userID).Scan(&driverID)
	if err != nil {
		t.Fatalf("failed to insert driver: %v", err)
	}

	var parkingID uuid.UUID
	err = pool.QueryRow(ctx, `
		INSERT INTO parking (name, address, status, latitude, longitude)
		VALUES ('Test Lot', '123 Main St', 'open', 19.432608, -99.133209)
		RETURNING id
	`).Scan(&parkingID)
	if err != nil {
		t.Fatalf("failed to insert parking: %v", err)
	}

	var spotID uuid.UUID
	err = pool.QueryRow(ctx, `
		INSERT INTO parking_spots (parking_id, spot_number, size, is_available, price_per_night)
		VALUES ($1, 'A1', 'standard', true, 24.00)
		RETURNING id
	`, parkingID).Scan(&spotID)
	if err != nil {
		t.Fatalf("failed to insert parking spot: %v", err)
	}

	var plateID uuid.UUID
	err = pool.QueryRow(ctx, `
		INSERT INTO driver_plates (driver_id, plate_number, is_default) VALUES ($1, 'TEST-001', true)
		RETURNING id
	`, driverID).Scan(&plateID)
	if err != nil {
		t.Fatalf("failed to insert plate: %v", err)
	}

	return testFixtures{driverID: driverID, spotID: spotID, plateID: plateID}
}

func TestPostgresReservationRepository_Create(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	queries := db.New(pool)
	repo := NewPostgresReservationRepository(queries)
	fx := seedTestData(t, pool)

	checkIn := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	checkOut := checkIn.Add(24 * time.Hour)
	price := types.NewMoney(decimal.NewFromFloat(24.00))

	reservation := &domain.Reservation{
		ID:            uuid.New(),
		DriverID:      fx.driverID,
		PlateID:       fx.plateID,
		ParkingSpotID: fx.spotID,
		Status:        domain.ReservationStatusConfirmed,
		TotalPrice:    price,
		CheckIn:       checkIn,
		CheckOut:      checkOut,
	}

	if err := repo.Create(context.Background(), reservation); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
}

func TestPostgresReservationRepository_FindByIDAndDriverID(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	queries := db.New(pool)
	repo := NewPostgresReservationRepository(queries)
	fx := seedTestData(t, pool)

	checkIn := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	checkOut := checkIn.Add(24 * time.Hour)
	price := types.NewMoney(decimal.NewFromFloat(24.00))

	reservation := &domain.Reservation{
		ID:            uuid.New(),
		DriverID:      fx.driverID,
		PlateID:       fx.plateID,
		ParkingSpotID: fx.spotID,
		Status:        domain.ReservationStatusConfirmed,
		TotalPrice:    price,
		CheckIn:       checkIn,
		CheckOut:      checkOut,
	}
	if err := repo.Create(context.Background(), reservation); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	t.Run("found when driver matches", func(t *testing.T) {
		// Find by the auto-assigned DB id: scan it back
		var dbID uuid.UUID
		err := pool.QueryRow(context.Background(), `SELECT id FROM reservations WHERE driver_id = $1`, fx.driverID).Scan(&dbID)
		if err != nil {
			t.Fatalf("failed to get reservation id: %v", err)
		}

		found, err := repo.FindByIDAndDriverID(context.Background(), dbID, fx.driverID)
		if err != nil {
			t.Fatalf("FindByIDAndDriverID failed: %v", err)
		}
		if found.DriverID != fx.driverID {
			t.Errorf("expected driverID %v, got %v", fx.driverID, found.DriverID)
		}
	})

	t.Run("ErrNotFound when driver does not match", func(t *testing.T) {
		var dbID uuid.UUID
		_ = pool.QueryRow(context.Background(), `SELECT id FROM reservations WHERE driver_id = $1`, fx.driverID).Scan(&dbID)

		_, err := repo.FindByIDAndDriverID(context.Background(), dbID, uuid.New())
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("ErrNotFound when reservation does not exist", func(t *testing.T) {
		_, err := repo.FindByIDAndDriverID(context.Background(), uuid.New(), fx.driverID)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("expected ErrNotFound, got %v", err)
		}
	})
}

func TestPostgresReservationRepository_CheckOverlap(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	queries := db.New(pool)
	repo := NewPostgresReservationRepository(queries)
	fx := seedTestData(t, pool)

	base := time.Now().UTC().Truncate(time.Microsecond)
	existingCheckIn := base.Add(10 * time.Hour)
	existingCheckOut := base.Add(34 * time.Hour) // 24h window

	price := types.NewMoney(decimal.NewFromFloat(24.00))
	reservation := &domain.Reservation{
		ID:            uuid.New(),
		DriverID:      fx.driverID,
		PlateID:       fx.plateID,
		ParkingSpotID: fx.spotID,
		Status:        domain.ReservationStatusConfirmed,
		TotalPrice:    price,
		CheckIn:       existingCheckIn,
		CheckOut:      existingCheckOut,
	}
	if err := repo.Create(context.Background(), reservation); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	tests := []struct {
		name        string
		checkIn     time.Time
		checkOut    time.Time
		wantOverlap bool
	}{
		{
			name:        "overlapping: starts during existing window",
			checkIn:     base.Add(20 * time.Hour),
			checkOut:    base.Add(44 * time.Hour),
			wantOverlap: true,
		},
		{
			name:        "overlapping: fully contains existing window",
			checkIn:     base.Add(5 * time.Hour),
			checkOut:    base.Add(40 * time.Hour),
			wantOverlap: true,
		},
		{
			name:        "not overlapping: ends before existing starts",
			checkIn:     base.Add(2 * time.Hour),
			checkOut:    base.Add(8 * time.Hour),
			wantOverlap: false,
		},
		{
			name:        "not overlapping: starts after existing ends",
			checkIn:     base.Add(36 * time.Hour),
			checkOut:    base.Add(60 * time.Hour),
			wantOverlap: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overlap, err := repo.CheckOverlap(context.Background(), fx.spotID, tt.checkIn, tt.checkOut)
			if err != nil {
				t.Fatalf("CheckOverlap failed: %v", err)
			}
			if overlap != tt.wantOverlap {
				t.Errorf("expected overlap=%v, got %v", tt.wantOverlap, overlap)
			}
		})
	}
}

func TestPostgresReservationRepository_FindConfirmedByDriverID(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	queries := db.New(pool)
	repo := NewPostgresReservationRepository(queries)
	fx := seedTestData(t, pool)

	t.Run("ErrNotFound when no confirmed reservation", func(t *testing.T) {
		_, err := repo.FindConfirmedByDriverID(context.Background(), fx.driverID)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("returns confirmed reservation", func(t *testing.T) {
		checkIn := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
		checkOut := checkIn.Add(24 * time.Hour)
		price := types.NewMoney(decimal.NewFromFloat(24.00))

		if err := repo.Create(context.Background(), &domain.Reservation{
			ID:            uuid.New(),
			DriverID:      fx.driverID,
			PlateID:       fx.plateID,
			ParkingSpotID: fx.spotID,
			Status:        domain.ReservationStatusConfirmed,
			TotalPrice:    price,
			CheckIn:       checkIn,
			CheckOut:      checkOut,
		}); err != nil {
			t.Fatalf("Create failed: %v", err)
		}

		res, err := repo.FindConfirmedByDriverID(context.Background(), fx.driverID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res == nil {
			t.Fatal("expected reservation, got nil")
		}
		if res.Status != domain.ReservationStatusConfirmed {
			t.Errorf("expected confirmed status, got %v", res.Status)
		}
	})
}

func TestPostgresReservationRepository_UpdateStatus(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	queries := db.New(pool)
	repo := NewPostgresReservationRepository(queries)
	fx := seedTestData(t, pool)

	checkIn := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	checkOut := checkIn.Add(24 * time.Hour)
	price := types.NewMoney(decimal.NewFromFloat(24.00))

	if err := repo.Create(context.Background(), &domain.Reservation{
		ID:            uuid.New(),
		DriverID:      fx.driverID,
		PlateID:       fx.plateID,
		ParkingSpotID: fx.spotID,
		Status:        domain.ReservationStatusConfirmed,
		TotalPrice:    price,
		CheckIn:       checkIn,
		CheckOut:      checkOut,
	}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	var dbID uuid.UUID
	_ = pool.QueryRow(context.Background(), `SELECT id FROM reservations WHERE driver_id = $1`, fx.driverID).Scan(&dbID)

	if err := repo.UpdateStatus(context.Background(), dbID, domain.ReservationStatusCancelled); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}

	var status string
	_ = pool.QueryRow(context.Background(), `SELECT status FROM reservations WHERE id = $1`, dbID).Scan(&status)
	if status != string(domain.ReservationStatusCancelled) {
		t.Errorf("expected cancelled status, got %v", status)
	}
}
