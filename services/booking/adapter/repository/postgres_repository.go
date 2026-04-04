package repository

import (
	"context"
	"errors"
	"time"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"
)

type PostgresReservationRepository struct {
	queries *db.Queries
}

func NewPostgresReservationRepository(queries *db.Queries) *PostgresReservationRepository {
	return &PostgresReservationRepository{queries: queries}
}

func (r *PostgresReservationRepository) Create(ctx context.Context, res *domain.Reservation) error {
	driverID := types.UUIDToPg(res.DriverID)
	plateID := types.UUIDToPg(res.PlateID)
	spotID := types.UUIDToPg(res.ParkingSpotID)

	_, err := r.queries.CreateReservation(ctx, db.CreateReservationParams{
		DriverID:      driverID,
		ParkingSpotID: spotID,
		PlateID:       plateID,
		Status:        string(res.Status),
		TotalPrice:    res.TotalPrice.Decimal,
		CheckIn:       pgtype.Timestamptz{Time: res.CheckIn, Valid: true},
		CheckOut:      pgtype.Timestamptz{Time: res.CheckOut, Valid: true},
	})
	return err
}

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

func (r *PostgresReservationRepository) FindByDriverID(ctx context.Context, driverID uuid.UUID, status string) ([]*domain.Reservation, error) {
	rows, err := r.queries.GetReservationsByDriverID(ctx, db.GetReservationsByDriverIDParams{
		DriverID:     types.UUIDToPg(driverID),
		StatusFilter: status,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Reservation, len(rows))
	for i, row := range rows {
		result[i] = toDomainReservation(row.ID, row.DriverID, row.PlateID, row.ParkingSpotID, row.Status, row.TotalPrice, row.CheckIn, row.CheckOut, row.CreatedAt, row.UpdatedAt)
	}
	return result, nil
}

func (r *PostgresReservationRepository) FindConfirmedByDriverID(ctx context.Context, driverID uuid.UUID) (*domain.Reservation, error) {
	row, err := r.queries.GetConfirmedReservationByDriverID(ctx, types.UUIDToPg(driverID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return toDomainReservation(row.ID, row.DriverID, row.PlateID, row.ParkingSpotID, row.Status, row.TotalPrice, row.CheckIn, row.CheckOut, row.CreatedAt, row.UpdatedAt), nil
}

func (r *PostgresReservationRepository) FindByIDAndDriverID(ctx context.Context, id uuid.UUID, driverID uuid.UUID) (*domain.Reservation, error) {
	row, err := r.queries.GetReservationByIDAndDriverID(ctx, db.GetReservationByIDAndDriverIDParams{
		ID:       types.UUIDToPg(id),
		DriverID: types.UUIDToPg(driverID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return toDomainReservation(row.ID, row.DriverID, row.PlateID, row.ParkingSpotID, row.Status, row.TotalPrice, row.CheckIn, row.CheckOut, row.CreatedAt, row.UpdatedAt), nil
}

func (r *PostgresReservationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ReservationStatus) error {
	return r.queries.UpdateReservationStatus(ctx, db.UpdateReservationStatusParams{
		ID:     types.UUIDToPg(id),
		Status: string(status),
	})
}

func (r *PostgresReservationRepository) UpdateCheckOutAndPrice(ctx context.Context, id uuid.UUID, checkOut time.Time, totalPrice types.Money) error {
	return r.queries.UpdateReservationCheckOutAndPrice(ctx, db.UpdateReservationCheckOutAndPriceParams{
		ID:         types.UUIDToPg(id),
		CheckOut:   pgtype.Timestamptz{Time: checkOut, Valid: true},
		TotalPrice: totalPrice.Decimal,
	})
}

func (r *PostgresReservationRepository) CheckOverlap(ctx context.Context, spotID uuid.UUID, checkIn, checkOut time.Time) (bool, error) {
	return r.queries.CheckOverlap(ctx, db.CheckOverlapParams{
		ParkingSpotID: types.UUIDToPg(spotID),
		CheckIn:       pgtype.Timestamptz{Time: checkIn, Valid: true},
		CheckOut:      pgtype.Timestamptz{Time: checkOut, Valid: true},
	})
}

func toDomainReservation(
	id, driverID, plateID, spotID pgtype.UUID,
	status string,
	totalPrice decimal.Decimal,
	checkIn, checkOut, createdAt, updatedAt pgtype.Timestamptz,
) *domain.Reservation {
	uid := types.PgToUUID(id)
	dID := types.PgToUUID(driverID)
	pID := types.PgToUUID(plateID)
	sID := types.PgToUUID(spotID)

	return &domain.Reservation{
		ID:            uid,
		DriverID:      dID,
		PlateID:       pID,
		ParkingSpotID: sID,
		Status:        domain.ReservationStatus(status),
		TotalPrice:    types.NewMoney(totalPrice),
		CheckIn:       checkIn.Time,
		CheckOut:      checkOut.Time,
		CreatedAt:     createdAt.Time,
		UpdatedAt:     updatedAt.Time,
	}
}
