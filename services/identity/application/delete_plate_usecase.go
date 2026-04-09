package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

type DeletePlateUseCase struct {
	plateRepo domain.PlateRepository
}

func NewDeletePlateUseCase(plateRepo domain.PlateRepository) *DeletePlateUseCase {
	return &DeletePlateUseCase{plateRepo: plateRepo}
}

func (uc *DeletePlateUseCase) Execute(ctx context.Context, driverID uuid.UUID, plateNumber string) error {
	if err := uc.plateRepo.Delete(ctx, driverID, plateNumber); err != nil {
		return fmt.Errorf("delete plate: %w", err)
	}
	return nil
}
