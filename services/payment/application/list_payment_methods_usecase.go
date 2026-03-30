package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/google/uuid"
)

type ListPaymentMethodsUseCase struct {
	repo domain.PaymentMethodRepository
}

func NewListPaymentMethodsUseCase(repo domain.PaymentMethodRepository) *ListPaymentMethodsUseCase {
	return &ListPaymentMethodsUseCase{repo: repo}
}

func (uc *ListPaymentMethodsUseCase) Execute(ctx context.Context, driverID uuid.UUID) ([]*domain.PaymentMethod, error) {
	methods, err := uc.repo.FindByDriverID(ctx, driverID)
	if err != nil {
		return nil, fmt.Errorf("list payment methods: %w", err)
	}
	return methods, nil
}
