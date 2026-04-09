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

type CreatePlateInput struct {
	Plate     string `json:"plate" binding:"required"`
	IsDefault bool   `json:"isDefault"`
}

type CreatePlateUseCase struct {
	plateRepo domain.PlateRepository
}

func NewCreatePlateUseCase(plateRepo domain.PlateRepository) *CreatePlateUseCase {
	return &CreatePlateUseCase{plateRepo: plateRepo}
}

func (uc *CreatePlateUseCase) Execute(ctx context.Context, driverID uuid.UUID, input CreatePlateInput) (*domain.Plate, error) {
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
		return nil, fmt.Errorf("create plate: %w", err)
	}

	return plate, nil
}
