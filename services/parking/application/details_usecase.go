package application

import (
	"context"

	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/google/uuid"
)

type DetailsUseCase struct {
	repo domain.ParkingRepository
}

func NewDetailsUseCase(repo domain.ParkingRepository) *DetailsUseCase {
	return &DetailsUseCase{repo: repo}
}

func (uc *DetailsUseCase) GetParkingDetails(ctx context.Context, id uuid.UUID) (*domain.Parking, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *DetailsUseCase) GetParkingSpots(ctx context.Context, parkingID uuid.UUID, availableOnly bool, size string) ([]*domain.ParkingSpot, error) {
	return uc.repo.FindSpotsByParkingID(ctx, parkingID, availableOnly, size)
}

func (uc *DetailsUseCase) GetParkingAmenities(ctx context.Context, parkingID uuid.UUID) ([]*domain.Amenity, error) {
	return uc.repo.FindAmenitiesByParkingID(ctx, parkingID)
}
