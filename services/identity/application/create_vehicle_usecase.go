package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

var ErrPlateAlreadyRegistered = errors.New("plate already registered to this driver")

type CreateVehicleInput struct {
	Plate     string `json:"plate" binding:"required"`
	IsDefault bool   `json:"isDefault"`
}

type CreateVehicleUseCase struct {
	plateRepo domain.PlateRepository
}

func NewCreateVehicleUseCase(plateRepo domain.PlateRepository) *CreateVehicleUseCase {
	return &CreateVehicleUseCase{plateRepo: plateRepo}
}

func (uc *CreateVehicleUseCase) Execute(ctx context.Context, driverID uuid.UUID, input CreateVehicleInput) (*domain.Plate, error) {
	plate := &domain.Plate{
		ID:          uuid.New(),
		DriverID:    driverID,
		PlateNumber: strings.ToUpper(strings.TrimSpace(input.Plate)),
		IsDefault:   input.IsDefault,
	}

	if err := uc.plateRepo.Create(ctx, plate); err != nil {
		if errors.Is(err, domain.ErrDuplicatePlate) {
			return nil, ErrPlateAlreadyRegistered
		}
		return nil, fmt.Errorf("create vehicle: %w", err)
	}

	return plate, nil
}
