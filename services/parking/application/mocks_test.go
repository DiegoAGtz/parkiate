package application

import (
	"context"

	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/google/uuid"
)

// stubParkingRepo is a configurable stub for domain.ParkingRepository.
type stubParkingRepo struct {
	listFn                             func(ctx context.Context, params domain.ListParams) (*domain.PagedResult[*domain.Parking], error)
	listPinsFn                         func(ctx context.Context, params domain.ListParams) (*domain.PagedResult[*domain.ParkingPin], error)
	findByIDFn                         func(ctx context.Context, id uuid.UUID) (*domain.Parking, error)
	findSpotByIDFn                     func(ctx context.Context, id uuid.UUID) (*domain.ParkingSpot, error)
	findSpotsByParkingIDFn             func(ctx context.Context, parkingID uuid.UUID, availableOnly bool, size string) ([]*domain.ParkingSpot, error)
	findAmenitiesByParkingIDFn         func(ctx context.Context, parkingID uuid.UUID) ([]*domain.Amenity, error)
	findTimetableByParkingIDFn         func(ctx context.Context, parkingID uuid.UUID) ([]*domain.TimetableEntry, error)
	findRatingsByParkingIDFn           func(ctx context.Context, parkingID uuid.UUID) ([]*domain.Rating, error)
	findRatingByReservationAndDriverFn func(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) (*domain.Rating, error)
	createRatingFn                     func(ctx context.Context, rating *domain.Rating) error
}

func (s *stubParkingRepo) List(ctx context.Context, params domain.ListParams) (*domain.PagedResult[*domain.Parking], error) {
	if s.listFn != nil {
		return s.listFn(ctx, params)
	}
	return &domain.PagedResult[*domain.Parking]{}, nil
}
func (s *stubParkingRepo) ListPins(ctx context.Context, params domain.ListParams) (*domain.PagedResult[*domain.ParkingPin], error) {
	if s.listPinsFn != nil {
		return s.listPinsFn(ctx, params)
	}
	return &domain.PagedResult[*domain.ParkingPin]{}, nil
}
func (s *stubParkingRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Parking, error) {
	if s.findByIDFn != nil {
		return s.findByIDFn(ctx, id)
	}
	return nil, domain.ErrNotFound
}
func (s *stubParkingRepo) FindSpotByID(ctx context.Context, id uuid.UUID) (*domain.ParkingSpot, error) {
	if s.findSpotByIDFn != nil {
		return s.findSpotByIDFn(ctx, id)
	}
	return nil, domain.ErrNotFound
}
func (s *stubParkingRepo) FindSpotsByParkingID(ctx context.Context, parkingID uuid.UUID, availableOnly bool, size string) ([]*domain.ParkingSpot, error) {
	if s.findSpotsByParkingIDFn != nil {
		return s.findSpotsByParkingIDFn(ctx, parkingID, availableOnly, size)
	}
	return nil, nil
}
func (s *stubParkingRepo) FindAmenitiesByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*domain.Amenity, error) {
	if s.findAmenitiesByParkingIDFn != nil {
		return s.findAmenitiesByParkingIDFn(ctx, parkingID)
	}
	return nil, nil
}
func (s *stubParkingRepo) FindTimetableByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*domain.TimetableEntry, error) {
	if s.findTimetableByParkingIDFn != nil {
		return s.findTimetableByParkingIDFn(ctx, parkingID)
	}
	return nil, nil
}
func (s *stubParkingRepo) FindRatingsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*domain.Rating, error) {
	if s.findRatingsByParkingIDFn != nil {
		return s.findRatingsByParkingIDFn(ctx, parkingID)
	}
	return nil, nil
}
func (s *stubParkingRepo) FindRatingByReservationAndDriver(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) (*domain.Rating, error) {
	if s.findRatingByReservationAndDriverFn != nil {
		return s.findRatingByReservationAndDriverFn(ctx, reservationID, driverID)
	}
	return nil, domain.ErrNotFound
}
func (s *stubParkingRepo) CreateRating(ctx context.Context, rating *domain.Rating) error {
	if s.createRatingFn != nil {
		return s.createRatingFn(ctx, rating)
	}
	return nil
}

// stubReservationVerifier is a configurable stub for domain.ReservationVerifier.
type stubReservationVerifier struct {
	verifyOwnershipFn func(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error
}

func (s *stubReservationVerifier) VerifyOwnership(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error {
	if s.verifyOwnershipFn != nil {
		return s.verifyOwnershipFn(ctx, reservationID, driverID)
	}
	return nil
}
