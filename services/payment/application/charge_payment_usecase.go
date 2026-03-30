package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var ErrInvalidPaymentMethod = errors.New("invalid payment method type")

type ChargePaymentInput struct {
	ReservationID   uuid.UUID  `json:"reservationId" binding:"required"`
	Amount          float64    `json:"amount" binding:"required,gt=0"`
	Currency        string     `json:"currency" binding:"required"`
	Method          string     `json:"method" binding:"required"`
	PaymentMethodID *uuid.UUID `json:"paymentMethodId"`
	WalletToken     *string    `json:"walletToken"`
}

var ErrReservationNotOwned = errors.New("reservation does not belong to this driver")

type ChargePaymentUseCase struct {
	paymentRepo         domain.PaymentRepository
	reservationVerifier domain.ReservationVerifier
}

func NewChargePaymentUseCase(paymentRepo domain.PaymentRepository, reservationVerifier domain.ReservationVerifier) *ChargePaymentUseCase {
	return &ChargePaymentUseCase{paymentRepo: paymentRepo, reservationVerifier: reservationVerifier}
}

func (uc *ChargePaymentUseCase) Execute(ctx context.Context, driverID uuid.UUID, input ChargePaymentInput) (*domain.Payment, error) {
	if err := uc.reservationVerifier.VerifyOwnership(ctx, input.ReservationID, driverID); err != nil {
		return nil, ErrReservationNotOwned
	}

	payment := &domain.Payment{
		ID:              uuid.New(),
		ReservationID:   input.ReservationID,
		DriverID:        driverID,
		Amount:          types.NewMoney(decimal.NewFromFloat(input.Amount)),
		Currency:        input.Currency,
		Status:          domain.PaymentStatusSucceeded, // Stub: actual processing not implemented
		Method:          input.Method,
		PaymentMethodID: input.PaymentMethodID,
		WalletToken:     input.WalletToken,
	}

	if err := uc.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("charge payment: %w", err)
	}

	return payment, nil
}
