package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/parking/domain"
)

type DiscoveryUseCase struct {
	repo domain.ParkingRepository
}

func NewDiscoveryUseCase(repo domain.ParkingRepository) *DiscoveryUseCase {
	return &DiscoveryUseCase{repo: repo}
}

func (uc *DiscoveryUseCase) List(ctx context.Context, params domain.ListParams) (*domain.PagedResult[*domain.Parking], error) {
	result, err := uc.repo.List(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list parkings: %w", err)
	}
	return result, nil
}

func (uc *DiscoveryUseCase) ListPins(ctx context.Context, params domain.ListParams) (*domain.PagedResult[*domain.ParkingPin], error) {
	result, err := uc.repo.ListPins(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list parking pins: %w", err)
	}
	return result, nil
}
