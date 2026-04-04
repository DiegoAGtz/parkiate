package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/google/uuid"
)

var (
	ErrCannotDeleteDefaultMethod = errors.New("cannot remove default payment method while others exist")
	ErrPaymentMethodNotFound     = errors.New("payment method not found")
)

type DeletePaymentMethodUseCase struct {
	repo domain.PaymentMethodRepository
}

func NewDeletePaymentMethodUseCase(repo domain.PaymentMethodRepository) *DeletePaymentMethodUseCase {
	return &DeletePaymentMethodUseCase{repo: repo}
}

func (uc *DeletePaymentMethodUseCase) Execute(ctx context.Context, driverID uuid.UUID, methodID uuid.UUID) error {
	method, err := uc.repo.FindByID(ctx, methodID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrPaymentMethodNotFound
		}
		return fmt.Errorf("delete payment method: find: %w", err)
	}

	if method.DriverID != driverID {
		return ErrPaymentMethodNotFound
	}

	if method.IsDefault {
		all, err := uc.repo.FindByDriverID(ctx, driverID)
		if err != nil {
			return fmt.Errorf("delete payment method: list methods: %w", err)
		}
		if len(all) > 1 {
			return ErrCannotDeleteDefaultMethod
		}
	}

	if err := uc.repo.Delete(ctx, methodID); err != nil {
		return fmt.Errorf("delete payment method: %w", err)
	}
	return nil
}
