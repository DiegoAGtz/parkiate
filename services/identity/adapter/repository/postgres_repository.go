package repository

import (
	"context"
	"errors"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type PostgresUserRepository struct {
	queries *db.Queries
}

func NewPostgresUserRepository(queries *db.Queries) *PostgresUserRepository {
	return &PostgresUserRepository{queries: queries}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user *domain.User) error {
	_, err := r.queries.CreateUser(ctx, db.CreateUserParams{
		Name:           user.Name,
		Email:          user.Email,
		ExternalAuthID: user.ExternalAuthID,
	})
	return err
}

func (r *PostgresUserRepository) FindByExternalAuthID(ctx context.Context, externalAuthID string) (*domain.User, error) {
	user, err := r.queries.GetUserByExternalAuthID(ctx, externalAuthID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomainUser(user), nil
}

func (r *PostgresUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := r.queries.GetUserByID(ctx, types.UUIDToPg(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomainUser(user), nil
}

func toDomainUser(u db.User) *domain.User {
	return &domain.User{
		ID:             types.PgToUUID(u.ID),
		Name:           u.Name,
		Email:          u.Email,
		ExternalAuthID: u.ExternalAuthID,
		CreatedAt:      u.CreatedAt.Time,
		UpdatedAt:      u.UpdatedAt.Time,
	}
}

type PostgresDriverRepository struct {
	queries *db.Queries
}

func NewPostgresDriverRepository(queries *db.Queries) *PostgresDriverRepository {
	return &PostgresDriverRepository{queries: queries}
}

func (r *PostgresDriverRepository) Create(ctx context.Context, d *domain.Driver) error {
	phone := pgtype.Text{String: "", Valid: false}
	if d.Phone != nil {
		phone = pgtype.Text{String: *d.Phone, Valid: true}
	}

	row, err := r.queries.CreateDriver(ctx, db.CreateDriverParams{
		ExternalAuthID:       d.ExternalAuthID,
		Name:                 d.Name,
		Email:                d.Email,
		Phone:                phone,
		NotificationsEnabled: d.NotificationsEnabled,
	})
	if err != nil {
		return err
	}

	created := toDomainDriver(row)
	d.ID = created.ID
	d.CreatedAt = created.CreatedAt
	d.UpdatedAt = created.UpdatedAt

	return nil
}

func (r *PostgresDriverRepository) FindByExternalAuthID(ctx context.Context, externalAuthID string) (*domain.Driver, error) {
	driver, err := r.queries.GetDriverByExternalAuthID(ctx, externalAuthID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomainDriver(driver), nil
}

func (r *PostgresDriverRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Driver, error) {
	driver, err := r.queries.GetDriverByID(ctx, types.UUIDToPg(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomainDriver(driver), nil
}

func (r *PostgresDriverRepository) UpdateProfile(ctx context.Context, driverID uuid.UUID, name *string, phone *string) (*domain.Driver, error) {
	pgName := pgtype.Text{Valid: false}
	if name != nil {
		pgName = pgtype.Text{String: *name, Valid: true}
	}

	pgPhone := pgtype.Text{Valid: false}
	if phone != nil {
		pgPhone = pgtype.Text{String: *phone, Valid: true}
	}

	driver, err := r.queries.UpdateDriverProfile(ctx, db.UpdateDriverProfileParams{
		ID:    types.UUIDToPg(driverID),
		Name:  pgName,
		Phone: pgPhone,
	})
	if err != nil {
		return nil, err
	}

	return toDomainDriver(driver), nil
}

type PostgresPlateRepository struct {
	queries *db.Queries
}

func NewPostgresPlateRepository(queries *db.Queries) *PostgresPlateRepository {
	return &PostgresPlateRepository{queries: queries}
}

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

func (r *PostgresPlateRepository) FindByDriverID(ctx context.Context, driverID uuid.UUID) ([]*domain.Plate, error) {
	rows, err := r.queries.GetDriverPlates(ctx, types.UUIDToPg(driverID))
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Plate, len(rows))
	for i, row := range rows {
		result[i] = &domain.Plate{
			ID:          types.PgToUUID(row.ID),
			DriverID:    types.PgToUUID(row.DriverID),
			PlateNumber: row.PlateNumber,
			IsDefault:   row.IsDefault,
		}
	}
	return result, nil
}

func (r *PostgresPlateRepository) Delete(ctx context.Context, driverID uuid.UUID, plateID uuid.UUID) error {
	return r.queries.DeleteDriverPlate(ctx, db.DeleteDriverPlateParams{
		DriverID: types.UUIDToPg(driverID),
		ID:       types.UUIDToPg(plateID),
	})
}

func toDomainDriver(d db.Driver) *domain.Driver {
	var phone *string
	if d.Phone.Valid {
		p := d.Phone.String
		phone = &p
	}

	return &domain.Driver{
		ID:                   types.PgToUUID(d.ID),
		ExternalAuthID:       d.ExternalAuthID,
		Name:                 d.Name,
		Email:                d.Email,
		Phone:                phone,
		NotificationsEnabled: d.NotificationsEnabled,
		CreatedAt:            d.CreatedAt.Time,
		UpdatedAt:            d.UpdatedAt.Time,
	}
}
