package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

type GetMeUseCase struct {
	driverRepo domain.DriverRepository
}

func NewGetMeUseCase(driverRepo domain.DriverRepository) *GetMeUseCase {
	return &GetMeUseCase{
		driverRepo: driverRepo,
	}
}

func (uc *GetMeUseCase) Execute(ctx context.Context, driverID uuid.UUID) (*domain.Driver, error) {
	driver, err := uc.driverRepo.FindByID(ctx, driverID)
	if err != nil {
		return nil, fmt.Errorf("get driver profile: %w", err)
	}
	return driver, nil
}
