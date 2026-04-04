package repository

import (
	"context"
	"errors"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type PostgresPaymentMethodRepository struct {
	queries *db.Queries
}

func NewPostgresPaymentMethodRepository(queries *db.Queries) *PostgresPaymentMethodRepository {
	return &PostgresPaymentMethodRepository{queries: queries}
}

func (r *PostgresPaymentMethodRepository) Create(ctx context.Context, method *domain.PaymentMethod) error {
	driverID := types.UUIDToPg(method.DriverID)

	lastFour := pgtype.Text{Valid: false}
	if method.LastFour != nil {
		lastFour = pgtype.Text{String: *method.LastFour, Valid: true}
	}

	brand := pgtype.Text{Valid: false}
	if method.Brand != nil {
		brand = pgtype.Text{String: *method.Brand, Valid: true}
	}

	_, err := r.queries.CreatePaymentMethod(ctx, db.CreatePaymentMethodParams{
		DriverID:      driverID,
		Type:          string(method.Type),
		ProviderToken: method.ProviderToken,
		LastFour:      lastFour,
		Brand:         brand,
		IsDefault:     method.IsDefault,
	})
	return err
}

func (r *PostgresPaymentMethodRepository) FindByDriverID(ctx context.Context, driverID uuid.UUID) ([]*domain.PaymentMethod, error) {
	rows, err := r.queries.GetPaymentMethodsByDriverID(ctx, types.UUIDToPg(driverID))
	if err != nil {
		return nil, err
	}

	result := make([]*domain.PaymentMethod, len(rows))
	for i, row := range rows {
		result[i] = toDomainPaymentMethod(row.ID, row.DriverID, row.Type, row.ProviderToken, row.LastFour, row.Brand, row.IsDefault, row.CreatedAt, row.UpdatedAt)
	}
	return result, nil
}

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

func (r *PostgresPaymentMethodRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeletePaymentMethod(ctx, types.UUIDToPg(id))
}

func toDomainPaymentMethod(
	id, driverID pgtype.UUID,
	methodType, providerToken string,
	lastFour, brand pgtype.Text,
	isDefault bool,
	createdAt, updatedAt pgtype.Timestamptz,
) *domain.PaymentMethod {
	uid := types.PgToUUID(id)
	dID := types.PgToUUID(driverID)

	var lastFourPtr *string
	if lastFour.Valid {
		lf := lastFour.String
		lastFourPtr = &lf
	}

	var brandPtr *string
	if brand.Valid {
		b := brand.String
		brandPtr = &b
	}

	return &domain.PaymentMethod{
		ID:            uid,
		DriverID:      dID,
		Type:          domain.PaymentMethodType(methodType),
		ProviderToken: providerToken,
		LastFour:      lastFourPtr,
		Brand:         brandPtr,
		IsDefault:     isDefault,
		CreatedAt:     createdAt.Time,
		UpdatedAt:     updatedAt.Time,
	}
}

// PostgresPaymentRepository handles payment transaction records
type PostgresPaymentRepository struct {
	queries *db.Queries
}

func NewPostgresPaymentRepository(queries *db.Queries) *PostgresPaymentRepository {
	return &PostgresPaymentRepository{queries: queries}
}

func (r *PostgresPaymentRepository) Create(ctx context.Context, payment *domain.Payment) error {
	reservationID := types.UUIDToPg(payment.ReservationID)
	driverID := types.UUIDToPg(payment.DriverID)

	paymentMethodID := pgtype.UUID{Valid: false}
	if payment.PaymentMethodID != nil {
		paymentMethodID = types.UUIDToPg(*payment.PaymentMethodID)
	}

	walletToken := pgtype.Text{Valid: false}
	if payment.WalletToken != nil {
		walletToken = pgtype.Text{String: *payment.WalletToken, Valid: true}
	}

	_, err := r.queries.CreatePayment(ctx, db.CreatePaymentParams{
		ReservationID:   reservationID,
		DriverID:        driverID,
		Amount:          types.NewMoney(payment.Amount.Decimal).Decimal,
		Currency:        payment.Currency,
		Status:          string(payment.Status),
		Method:          payment.Method,
		PaymentMethodID: paymentMethodID,
		WalletToken:     walletToken,
	})
	return err
}
