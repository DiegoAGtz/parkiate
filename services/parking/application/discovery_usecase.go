package application

import (
	"context"

	"github.com/diegoagtz/parking/services/parking/domain"
)

type DiscoveryUseCase struct {
	repo domain.ParkingRepository
}

func NewDiscoveryUseCase(repo domain.ParkingRepository) *DiscoveryUseCase {
	return &DiscoveryUseCase{repo: repo}
}

func (uc *DiscoveryUseCase) FindNearby(ctx context.Context, params domain.FindNearbyParams) ([]*domain.Parking, error) {
	return uc.repo.FindNearby(ctx, params)
}

func (uc *DiscoveryUseCase) Search(ctx context.Context, params domain.SearchParams) ([]*domain.Parking, error) {
	return uc.repo.Search(ctx, params)
}

func (uc *DiscoveryUseCase) Autocomplete(ctx context.Context, query string) ([]*domain.Parking, error) {
	return uc.repo.Autocomplete(ctx, query)
}
