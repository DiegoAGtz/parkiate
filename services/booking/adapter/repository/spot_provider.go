package repository

import (
	"context"

	parking_domain "github.com/diegoagtz/parking/services/parking/domain"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

// SpotProvider implements booking domain.SpotPriceProvider by delegating to parking repository
type SpotProvider struct {
	parkingRepo parking_domain.ParkingRepository
}

func NewSpotProvider(parkingRepo parking_domain.ParkingRepository) *SpotProvider {
	return &SpotProvider{parkingRepo: parkingRepo}
}

func (p *SpotProvider) GetSpotPrice(ctx context.Context, spotID uuid.UUID) (types.Money, error) {
	spot, err := p.parkingRepo.FindSpotByID(ctx, spotID)
	if err != nil {
		return types.NewMoneyFromFloat(0), err
	}
	return spot.PricePerNight, nil
}

func (p *SpotProvider) IsSpotAvailable(ctx context.Context, spotID uuid.UUID) (bool, error) {
	spot, err := p.parkingRepo.FindSpotByID(ctx, spotID)
	if err != nil {
		return false, err
	}
	return spot.IsAvailable, nil
}
