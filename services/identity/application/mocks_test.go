package application

import (
	"context"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

// stubUserRepo is a configurable stub for domain.UserRepository.
type stubUserRepo struct {
	createFn      func(ctx context.Context, user *domain.User) error
	findByEmailFn func(ctx context.Context, email string) (*domain.User, error)
	findByIDFn    func(ctx context.Context, id uuid.UUID) (*domain.User, error)
}

func (s *stubUserRepo) Create(ctx context.Context, user *domain.User) error {
	if s.createFn != nil {
		return s.createFn(ctx, user)
	}
	return nil
}
func (s *stubUserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	if s.findByEmailFn != nil {
		return s.findByEmailFn(ctx, email)
	}
	return nil, domain.ErrNotFound
}
func (s *stubUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	if s.findByIDFn != nil {
		return s.findByIDFn(ctx, id)
	}
	return nil, domain.ErrNotFound
}

// stubDriverRepo is a configurable stub for domain.DriverRepository.
type stubDriverRepo struct {
	createFn            func(ctx context.Context, driver *domain.Driver) error
	findByUserIDFn      func(ctx context.Context, userID uuid.UUID) (*domain.Driver, error)
	findByIDFn          func(ctx context.Context, id uuid.UUID) (*domain.Driver, error)
	updatePreferencesFn func(ctx context.Context, driverID uuid.UUID, notificationsEnabled bool) error
	updateProfileFn     func(ctx context.Context, driverID uuid.UUID, name *string, phone *string) (*domain.Driver, error)
}

func (s *stubDriverRepo) Create(ctx context.Context, driver *domain.Driver) error {
	if s.createFn != nil {
		return s.createFn(ctx, driver)
	}
	return nil
}
func (s *stubDriverRepo) FindByUserID(ctx context.Context, userID uuid.UUID) (*domain.Driver, error) {
	if s.findByUserIDFn != nil {
		return s.findByUserIDFn(ctx, userID)
	}
	return &domain.Driver{}, nil
}
func (s *stubDriverRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Driver, error) {
	if s.findByIDFn != nil {
		return s.findByIDFn(ctx, id)
	}
	return &domain.Driver{}, nil
}
func (s *stubDriverRepo) UpdatePreferences(ctx context.Context, driverID uuid.UUID, notificationsEnabled bool) error {
	if s.updatePreferencesFn != nil {
		return s.updatePreferencesFn(ctx, driverID, notificationsEnabled)
	}
	return nil
}
func (s *stubDriverRepo) UpdateProfile(ctx context.Context, driverID uuid.UUID, name *string, phone *string) (*domain.Driver, error) {
	if s.updateProfileFn != nil {
		return s.updateProfileFn(ctx, driverID, name, phone)
	}
	return &domain.Driver{}, nil
}

// stubPlateRepo is a configurable stub for domain.PlateRepository.
type stubPlateRepo struct {
	createFn         func(ctx context.Context, plate *domain.Plate) error
	findByDriverIDFn func(ctx context.Context, driverID uuid.UUID) ([]*domain.Plate, error)
	deleteFn         func(ctx context.Context, driverID uuid.UUID, plateNumber string) error
}

func (s *stubPlateRepo) Create(ctx context.Context, plate *domain.Plate) error {
	if s.createFn != nil {
		return s.createFn(ctx, plate)
	}
	return nil
}
func (s *stubPlateRepo) FindByDriverID(ctx context.Context, driverID uuid.UUID) ([]*domain.Plate, error) {
	if s.findByDriverIDFn != nil {
		return s.findByDriverIDFn(ctx, driverID)
	}
	return nil, nil
}
func (s *stubPlateRepo) Delete(ctx context.Context, driverID uuid.UUID, plateNumber string) error {
	if s.deleteFn != nil {
		return s.deleteFn(ctx, driverID, plateNumber)
	}
	return nil
}
