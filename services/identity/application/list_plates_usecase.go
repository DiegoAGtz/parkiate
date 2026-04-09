package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

type ListPlatesUseCase struct {
	plateRepo domain.PlateRepository
}

func NewListPlatesUseCase(plateRepo domain.PlateRepository) *ListPlatesUseCase {
	return &ListPlatesUseCase{plateRepo: plateRepo}
}

func (uc *ListPlatesUseCase) Execute(ctx context.Context, driverID uuid.UUID) ([]*domain.Plate, error) {
	plates, err := uc.plateRepo.FindByDriverID(ctx, driverID)
	if err != nil {
		return nil, fmt.Errorf("list plates: %w", err)
	}
	return plates, nil
}
