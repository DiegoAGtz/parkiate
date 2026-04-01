package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/diegoagtz/parking/services/identity/domain"
)

type ProvisionDriverUseCase struct {
	driverRepo domain.DriverRepository
}

func NewProvisionDriverUseCase(driverRepo domain.DriverRepository) *ProvisionDriverUseCase {
	return &ProvisionDriverUseCase{
		driverRepo: driverRepo,
	}
}

type ProvisionDriverInput struct {
	ExternalAuthID string
	Name           string
	Email          string
}

// Execute returns the existing driver for the given external auth ID, or creates one.
func (uc *ProvisionDriverUseCase) Execute(ctx context.Context, input ProvisionDriverInput) (*domain.Driver, error) {
	driver, err := uc.driverRepo.FindByExternalAuthID(ctx, input.ExternalAuthID)
	if err == nil {
		return driver, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("find driver by external auth ID: %w", err)
	}

	newDriver := domain.NewDriver(input.ExternalAuthID, input.Name, input.Email)
	if err := uc.driverRepo.Create(ctx, newDriver); err != nil {
		// Handle race condition: another request may have created the driver concurrently.
		// Retry the lookup if create fails.
		driver, retryErr := uc.driverRepo.FindByExternalAuthID(ctx, input.ExternalAuthID)
		if retryErr != nil {
			return nil, fmt.Errorf("create driver: %w", err)
		}
		return driver, nil
	}

	return newDriver, nil
}
