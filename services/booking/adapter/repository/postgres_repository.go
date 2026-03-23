package repository

import (
	"context"
	"time"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresReservationRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewPostgresReservationRepository(pool *pgxpool.Pool, queries *db.Queries) *PostgresReservationRepository {
	return &PostgresReservationRepository{
		pool:    pool,
		queries: queries,
	}
}

func (r *PostgresReservationRepository) Create(ctx context.Context, res *domain.Reservation) error {
	// Use transaction for reservation + reservation_detail
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)

	driverID := pgtype.UUID{}
	_ = driverID.Scan(res.DriverID.String())
	plateID := pgtype.UUID{}
	_ = plateID.Scan(res.PlateID.String())
	spotID := pgtype.UUID{}
	_ = spotID.Scan(res.ParkingSpotID.String())

	dbRes, err := qtx.CreateReservation(ctx, db.CreateReservationParams{
		DriverID:   driverID,
		PlateID:    plateID,
		Status:     string(res.Status),
		TotalPrice: res.TotalPrice.Decimal,
		CheckIn:    pgtype.Timestamptz{Time: res.CheckIn, Valid: true},
		CheckOut:   pgtype.Timestamptz{Time: res.CheckOut, Valid: true},
	})
	if err != nil {
		return err
	}

	// Update domain entity ID from DB if necessary, but here we set it
	// Wait, CreateReservation in my SQL doesn't take ID, it returns *.
	resID := dbRes.ID

	err = qtx.CreateReservationDetail(ctx, db.CreateReservationDetailParams{
		ReservationID: resID,
		ParkingSpotID: spotID,
	})
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresReservationRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Reservation, error) {
	pgID := pgtype.UUID{}
	_ = pgID.Scan(id.String())

	row, err := r.queries.GetReservationByID(ctx, pgID)
	if err != nil {
		return nil, err
	}

	uid, _ := uuid.FromBytes(row.ID.Bytes[:])
	dID, _ := uuid.FromBytes(row.DriverID.Bytes[:])
	pID, _ := uuid.FromBytes(row.PlateID.Bytes[:])
	sID, _ := uuid.FromBytes(row.ParkingSpotID.Bytes[:])

	return &domain.Reservation{
		ID:            uid,
		DriverID:      dID,
		PlateID:       pID,
		ParkingSpotID: sID,
		Status:        domain.ReservationStatus(row.Status),
		TotalPrice:    types.NewMoney(row.TotalPrice),
		CheckIn:       row.CheckIn.Time,
		CheckOut:      row.CheckOut.Time,
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}, nil
}

func (r *PostgresReservationRepository) FindByDriverID(ctx context.Context, driverID uuid.UUID, status string) ([]*domain.Reservation, error) {
	pgDriverID := pgtype.UUID{}
	_ = pgDriverID.Scan(driverID.String())

	rows, err := r.queries.GetReservationsByDriverID(ctx, db.GetReservationsByDriverIDParams{
		DriverID: pgDriverID,
		Column2:  status,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Reservation, len(rows))
	for i, row := range rows {
		uid, _ := uuid.FromBytes(row.ID.Bytes[:])
		dID, _ := uuid.FromBytes(row.DriverID.Bytes[:])
		pID, _ := uuid.FromBytes(row.PlateID.Bytes[:])
		sID, _ := uuid.FromBytes(row.ParkingSpotID.Bytes[:])

		result[i] = &domain.Reservation{
			ID:            uid,
			DriverID:      dID,
			PlateID:       pID,
			ParkingSpotID: sID,
			Status:        domain.ReservationStatus(row.Status),
			TotalPrice:    types.NewMoney(row.TotalPrice),
			CheckIn:       row.CheckIn.Time,
			CheckOut:      row.CheckOut.Time,
			CreatedAt:     row.CreatedAt.Time,
			UpdatedAt:     row.UpdatedAt.Time,
		}
	}
	return result, nil
}

func (r *PostgresReservationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ReservationStatus) error {
	pgID := pgtype.UUID{}
	_ = pgID.Scan(id.String())

	return r.queries.UpdateReservationStatus(ctx, db.UpdateReservationStatusParams{
		ID:     pgID,
		Status: string(status),
	})
}

func (r *PostgresReservationRepository) CheckOverlap(ctx context.Context, spotID uuid.UUID, checkIn, checkOut time.Time) (bool, error) {
	pgSpotID := pgtype.UUID{}
	_ = pgSpotID.Scan(spotID.String())

	return r.queries.CheckOverlap(ctx, db.CheckOverlapParams{
		ParkingSpotID: pgSpotID,
		CheckIn:       pgtype.Timestamptz{Time: checkIn, Valid: true},
		CheckOut:      pgtype.Timestamptz{Time: checkOut, Valid: true},
	})
}
