package handler

import (
	"context"

	"github.com/diegoagtz/parking/services/identity/application"
	"github.com/diegoagtz/parking/shared/middleware"
)

// ProvisionDriverAdapter adapts the identity use case to the middleware's DriverProvisioner interface.
type ProvisionDriverAdapter struct {
	uc *application.ProvisionDriverUseCase
}

func NewProvisionDriverAdapter(uc *application.ProvisionDriverUseCase) *ProvisionDriverAdapter {
	return &ProvisionDriverAdapter{uc: uc}
}

func (a *ProvisionDriverAdapter) Execute(ctx context.Context, input middleware.ProvisionDriverInput) (*middleware.ProvisionedDriver, error) {
	driver, err := a.uc.Execute(ctx, application.ProvisionDriverInput{
		ExternalAuthID: input.ExternalAuthID,
		Name:           input.Name,
		Email:          input.Email,
	})
	if err != nil {
		return nil, err
	}
	return &middleware.ProvisionedDriver{ID: driver.ID}, nil
}
