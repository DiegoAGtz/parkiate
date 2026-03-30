package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/google/uuid"
)

type CreatePaymentMethodInput struct {
	Type      string `json:"type" binding:"required"`
	Token     string `json:"token" binding:"required"`
	IsDefault bool   `json:"isDefault"`
}

type CreatePaymentMethodUseCase struct {
	repo domain.PaymentMethodRepository
}

func NewCreatePaymentMethodUseCase(repo domain.PaymentMethodRepository) *CreatePaymentMethodUseCase {
	return &CreatePaymentMethodUseCase{repo: repo}
}

func (uc *CreatePaymentMethodUseCase) Execute(ctx context.Context, driverID uuid.UUID, input CreatePaymentMethodInput) (*domain.PaymentMethod, error) {
	method := &domain.PaymentMethod{
		ID:            uuid.New(),
		DriverID:      driverID,
		Type:          domain.PaymentMethodType(input.Type),
		ProviderToken: input.Token,
		IsDefault:     input.IsDefault,
	}

	if err := uc.repo.Create(ctx, method); err != nil {
		return nil, fmt.Errorf("create payment method: %w", err)
	}

	return method, nil
}
