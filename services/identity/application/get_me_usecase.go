package application

import (
	"context"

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

func (uc *GetMeUseCase) Execute(ctx context.Context, userID uuid.UUID) (*domain.Driver, error) {
	return uc.driverRepo.FindByUserID(ctx, userID)
}
