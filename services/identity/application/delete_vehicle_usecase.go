package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

type DeleteVehicleUseCase struct {
	plateRepo domain.PlateRepository
}

func NewDeleteVehicleUseCase(plateRepo domain.PlateRepository) *DeleteVehicleUseCase {
	return &DeleteVehicleUseCase{plateRepo: plateRepo}
}

func (uc *DeleteVehicleUseCase) Execute(ctx context.Context, driverID uuid.UUID, plateNumber string) error {
	if err := uc.plateRepo.Delete(ctx, driverID, plateNumber); err != nil {
		return fmt.Errorf("delete vehicle: %w", err)
	}
	return nil
}
