package repository

import (
	"context"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/google/uuid"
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
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
	})
	return err
}

func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return toDomainUser(user), nil
}

func (r *PostgresUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	pgID := pgtype.UUID{}
	if err := pgID.Scan(id.String()); err != nil {
		return nil, err
	}

	user, err := r.queries.GetUserByID(ctx, pgID)
	if err != nil {
		return nil, err
	}

	return toDomainUser(user), nil
}

func toDomainUser(u db.User) *domain.User {
	uid, _ := uuid.FromBytes(u.ID.Bytes[:])

	return &domain.User{
		ID:           uid,
		Name:         u.Name,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		CreatedAt:    u.CreatedAt.Time,
		UpdatedAt:    u.UpdatedAt.Time,
	}
}

type PostgresDriverRepository struct {
	queries *db.Queries
}

func NewPostgresDriverRepository(queries *db.Queries) *PostgresDriverRepository {
	return &PostgresDriverRepository{queries: queries}
}

func (r *PostgresDriverRepository) Create(ctx context.Context, d *domain.Driver) error {
	userID := pgtype.UUID{}
	if err := userID.Scan(d.UserID.String()); err != nil {
		return err
	}

	phone := pgtype.Text{String: "", Valid: false}
	if d.Phone != nil {
		phone = pgtype.Text{String: *d.Phone, Valid: true}
	}

	_, err := r.queries.CreateDriver(ctx, db.CreateDriverParams{
		UserID:               userID,
		Name:                 d.Name,
		Email:                d.Email,
		Phone:                phone,
		NotificationsEnabled: d.NotificationsEnabled,
	})
	return err
}

func (r *PostgresDriverRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*domain.Driver, error) {
	pgUserID := pgtype.UUID{}
	if err := pgUserID.Scan(userID.String()); err != nil {
		return nil, err
	}

	driver, err := r.queries.GetDriverByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	return toDomainDriver(driver), nil
}

func (r *PostgresDriverRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Driver, error) {
	pgID := pgtype.UUID{}
	if err := pgID.Scan(id.String()); err != nil {
		return nil, err
	}

	driver, err := r.queries.GetDriverByID(ctx, pgID)
	if err != nil {
		return nil, err
	}

	return toDomainDriver(driver), nil
}

func (r *PostgresDriverRepository) UpdatePreferences(ctx context.Context, driverID uuid.UUID, notificationsEnabled bool) error {
	pgID := pgtype.UUID{}
	_ = pgID.Scan(driverID.String())

	return r.queries.UpdateDriverPreferences(ctx, db.UpdateDriverPreferencesParams{
		ID:                   pgID,
		NotificationsEnabled: notificationsEnabled,
	})
}

type PostgresPlateRepository struct {
	queries *db.Queries
}

func NewPostgresPlateRepository(queries *db.Queries) *PostgresPlateRepository {
	return &PostgresPlateRepository{queries: queries}
}

func (r *PostgresPlateRepository) Create(ctx context.Context, p *domain.Plate) error {
	driverID := pgtype.UUID{}
	_ = driverID.Scan(p.DriverID.String())

	_, err := r.queries.CreateDriverPlate(ctx, db.CreateDriverPlateParams{
		DriverID:    driverID,
		PlateNumber: p.PlateNumber,
		IsDefault:   p.IsDefault,
	})
	return err
}

func (r *PostgresPlateRepository) FindByDriverID(ctx context.Context, driverID uuid.UUID) ([]*domain.Plate, error) {
	pgDriverID := pgtype.UUID{}
	_ = pgDriverID.Scan(driverID.String())

	rows, err := r.queries.GetDriverPlates(ctx, pgDriverID)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Plate, len(rows))
	for i, row := range rows {
		uid, _ := uuid.FromBytes(row.ID.Bytes[:])
		dID, _ := uuid.FromBytes(row.DriverID.Bytes[:])
		result[i] = &domain.Plate{
			ID:          uid,
			DriverID:    dID,
			PlateNumber: row.PlateNumber,
			IsDefault:   row.IsDefault,
		}
	}
	return result, nil
}

func (r *PostgresPlateRepository) Delete(ctx context.Context, driverID uuid.UUID, plateNumber string) error {
	pgDriverID := pgtype.UUID{}
	_ = pgDriverID.Scan(driverID.String())

	return r.queries.DeleteDriverPlate(ctx, db.DeleteDriverPlateParams{
		DriverID:    pgDriverID,
		PlateNumber: plateNumber,
	})
}

func toDomainDriver(d db.Driver) *domain.Driver {
	uid, _ := uuid.FromBytes(d.ID.Bytes[:])
	userID, _ := uuid.FromBytes(d.UserID.Bytes[:])

	var phone *string
	if d.Phone.Valid {
		p := d.Phone.String
		phone = &p
	}

	return &domain.Driver{
		ID:                   uid,
		UserID:               userID,
		Name:                 d.Name,
		Email:                d.Email,
		Phone:                phone,
		NotificationsEnabled: d.NotificationsEnabled,
		CreatedAt:            d.CreatedAt.Time,
		UpdatedAt:            d.UpdatedAt.Time,
	}
}
