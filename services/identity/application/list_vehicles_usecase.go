package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

type ListVehiclesUseCase struct {
	plateRepo domain.PlateRepository
}

func NewListVehiclesUseCase(plateRepo domain.PlateRepository) *ListVehiclesUseCase {
	return &ListVehiclesUseCase{plateRepo: plateRepo}
}

func (uc *ListVehiclesUseCase) Execute(ctx context.Context, driverID uuid.UUID) ([]*domain.Plate, error) {
	plates, err := uc.plateRepo.FindByDriverID(ctx, driverID)
	if err != nil {
		return nil, fmt.Errorf("list vehicles: %w", err)
	}
	return plates, nil
}
