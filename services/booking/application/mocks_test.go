package application

import (
	"context"
	"time"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

// stubReservationRepo is a configurable stub for domain.ReservationRepository.
type stubReservationRepo struct {
	createFn                  func(ctx context.Context, r *domain.Reservation) error
	findByIDFn                func(ctx context.Context, id uuid.UUID) (*domain.Reservation, error)
	findByDriverIDFn          func(ctx context.Context, driverID uuid.UUID, status string) ([]*domain.Reservation, error)
	findConfirmedByDriverIDFn func(ctx context.Context, driverID uuid.UUID) (*domain.Reservation, error)
	findByIDAndDriverIDFn     func(ctx context.Context, id uuid.UUID, driverID uuid.UUID) (*domain.Reservation, error)
	updateStatusFn            func(ctx context.Context, id uuid.UUID, status domain.ReservationStatus) error
	updateCheckOutAndPriceFn  func(ctx context.Context, id uuid.UUID, checkOut time.Time, price types.Money) error
	checkOverlapFn            func(ctx context.Context, spotID uuid.UUID, checkIn, checkOut time.Time) (bool, error)
}

func (s *stubReservationRepo) Create(ctx context.Context, r *domain.Reservation) error {
	if s.createFn != nil {
		return s.createFn(ctx, r)
	}
	return nil
}
func (s *stubReservationRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Reservation, error) {
	if s.findByIDFn != nil {
		return s.findByIDFn(ctx, id)
	}
	return nil, domain.ErrNotFound
}
func (s *stubReservationRepo) FindByDriverID(ctx context.Context, driverID uuid.UUID, status string) ([]*domain.Reservation, error) {
	if s.findByDriverIDFn != nil {
		return s.findByDriverIDFn(ctx, driverID, status)
	}
	return nil, nil
}
func (s *stubReservationRepo) FindConfirmedByDriverID(ctx context.Context, driverID uuid.UUID) (*domain.Reservation, error) {
	if s.findConfirmedByDriverIDFn != nil {
		return s.findConfirmedByDriverIDFn(ctx, driverID)
	}
	return nil, domain.ErrNotFound
}
func (s *stubReservationRepo) FindByIDAndDriverID(ctx context.Context, id uuid.UUID, driverID uuid.UUID) (*domain.Reservation, error) {
	if s.findByIDAndDriverIDFn != nil {
		return s.findByIDAndDriverIDFn(ctx, id, driverID)
	}
	return nil, domain.ErrNotFound
}
func (s *stubReservationRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ReservationStatus) error {
	if s.updateStatusFn != nil {
		return s.updateStatusFn(ctx, id, status)
	}
	return nil
}
func (s *stubReservationRepo) UpdateCheckOutAndPrice(ctx context.Context, id uuid.UUID, checkOut time.Time, price types.Money) error {
	if s.updateCheckOutAndPriceFn != nil {
		return s.updateCheckOutAndPriceFn(ctx, id, checkOut, price)
	}
	return nil
}
func (s *stubReservationRepo) CheckOverlap(ctx context.Context, spotID uuid.UUID, checkIn, checkOut time.Time) (bool, error) {
	if s.checkOverlapFn != nil {
		return s.checkOverlapFn(ctx, spotID, checkIn, checkOut)
	}
	return false, nil
}

// stubSpotProvider is a configurable stub for domain.SpotPriceProvider.
type stubSpotProvider struct {
	getSpotPriceFn    func(ctx context.Context, spotID uuid.UUID) (types.Money, error)
	isSpotAvailableFn func(ctx context.Context, spotID uuid.UUID) (bool, error)
}

func (s *stubSpotProvider) GetSpotPrice(ctx context.Context, spotID uuid.UUID) (types.Money, error) {
	if s.getSpotPriceFn != nil {
		return s.getSpotPriceFn(ctx, spotID)
	}
	rate, _ := types.NewMoneyFromString("24.00")
	return rate, nil
}
func (s *stubSpotProvider) IsSpotAvailable(ctx context.Context, spotID uuid.UUID) (bool, error) {
	if s.isSpotAvailableFn != nil {
		return s.isSpotAvailableFn(ctx, spotID)
	}
	return true, nil
}
