package application

import (
	"context"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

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
