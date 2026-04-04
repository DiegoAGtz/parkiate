package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

type UpdateDriverProfileInput struct {
	Name  *string `json:"name" binding:"omitempty,min=1,max=100"`
	Phone *string `json:"phone" binding:"omitempty,min=1,max=20"`
}

type UpdateDriverProfileUseCase struct {
	driverRepo domain.DriverRepository
}

func NewUpdateDriverProfileUseCase(driverRepo domain.DriverRepository) *UpdateDriverProfileUseCase {
	return &UpdateDriverProfileUseCase{driverRepo: driverRepo}
}

func (uc *UpdateDriverProfileUseCase) Execute(ctx context.Context, driverID uuid.UUID, input UpdateDriverProfileInput) (*domain.Driver, error) {
	driver, err := uc.driverRepo.UpdateProfile(ctx, driverID, input.Name, input.Phone)
	if err != nil {
		return nil, fmt.Errorf("update driver profile: %w", err)
	}
	return driver, nil
}
