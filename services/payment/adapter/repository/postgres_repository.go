package repository

import (
	"context"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type PostgresPaymentRepository struct {
	queries *db.Queries
}

func NewPostgresPaymentRepository(queries *db.Queries) *PostgresPaymentRepository {
	return &PostgresPaymentRepository{queries: queries}
}

func (r *PostgresPaymentRepository) Create(ctx context.Context, method *domain.PaymentMethod) error {
	driverID := pgtype.UUID{}
	_ = driverID.Scan(method.DriverID.String())

	lastFour := pgtype.Text{Valid: false}
	if method.LastFour != nil {
		lastFour = pgtype.Text{String: *method.LastFour, Valid: true}
	}

	_, err := r.queries.CreatePaymentMethod(ctx, db.CreatePaymentMethodParams{
		DriverID:      driverID,
		Type:          string(method.Type),
		ProviderToken: method.ProviderToken,
		LastFour:      lastFour,
		IsDefault:     method.IsDefault,
	})
	return err
}

func (r *PostgresPaymentRepository) FindByDriverID(ctx context.Context, driverID uuid.UUID) ([]*domain.PaymentMethod, error) {
	pgDriverID := pgtype.UUID{}
	_ = pgDriverID.Scan(driverID.String())

	rows, err := r.queries.GetPaymentMethodsByDriverID(ctx, pgDriverID)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.PaymentMethod, len(rows))
	for i, row := range rows {
		uid, _ := uuid.FromBytes(row.ID.Bytes[:])
		dID, _ := uuid.FromBytes(row.DriverID.Bytes[:])
		var lastFour *string
		if row.LastFour.Valid {
			lf := row.LastFour.String
			lastFour = &lf
		}

		result[i] = &domain.PaymentMethod{
			ID:            uid,
			DriverID:      dID,
			Type:          domain.PaymentMethodType(row.Type),
			ProviderToken: row.ProviderToken,
			LastFour:      lastFour,
			IsDefault:     row.IsDefault,
			CreatedAt:     row.CreatedAt.Time,
			UpdatedAt:     row.UpdatedAt.Time,
		}
	}
	return result, nil
}

func (r *PostgresPaymentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	pgID := pgtype.UUID{}
	_ = pgID.Scan(id.String())
	return r.queries.DeletePaymentMethod(ctx, pgID)
}
