package application

import (
	"context"
	"fmt"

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
	parking, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get parking details: %w", err)
	}
	return parking, nil
}

func (uc *DetailsUseCase) GetParkingSpots(ctx context.Context, parkingID uuid.UUID, availableOnly bool, size string) ([]*domain.ParkingSpot, error) {
	spots, err := uc.repo.FindSpotsByParkingID(ctx, parkingID, availableOnly, size)
	if err != nil {
		return nil, fmt.Errorf("get parking spots: %w", err)
	}
	return spots, nil
}

func (uc *DetailsUseCase) GetParkingAmenities(ctx context.Context, parkingID uuid.UUID) ([]*domain.Amenity, error) {
	amenities, err := uc.repo.FindAmenitiesByParkingID(ctx, parkingID)
	if err != nil {
		return nil, fmt.Errorf("get parking amenities: %w", err)
	}
	return amenities, nil
}
