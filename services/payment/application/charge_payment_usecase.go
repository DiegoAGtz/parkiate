package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/payment/domain"
	shared_adapter "github.com/diegoagtz/parking/shared/adapter"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ChargePaymentInput struct {
	ReservationID   uuid.UUID  `json:"reservationId" binding:"required"`
	Amount          string     `json:"amount" binding:"required"`
	Currency        string     `json:"currency" binding:"required"`
	Method          string     `json:"method" binding:"required"`
	PaymentMethodID *uuid.UUID `json:"paymentMethodId"`
	WalletToken     *string    `json:"walletToken"`
}

type ChargePaymentUseCase struct {
	paymentRepo         domain.PaymentRepository
	reservationVerifier domain.ReservationVerifier
}

func NewChargePaymentUseCase(paymentRepo domain.PaymentRepository, reservationVerifier domain.ReservationVerifier) *ChargePaymentUseCase {
	return &ChargePaymentUseCase{paymentRepo: paymentRepo, reservationVerifier: reservationVerifier}
}

func (uc *ChargePaymentUseCase) Execute(ctx context.Context, driverID uuid.UUID, input ChargePaymentInput) (*domain.Payment, error) {
	if err := uc.reservationVerifier.VerifyOwnership(ctx, input.ReservationID, driverID); err != nil {
		return nil, shared_adapter.ErrReservationNotOwned
	}

	amount, err := decimal.NewFromString(input.Amount)
	if err != nil || amount.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("charge payment: invalid amount")
	}

	payment := &domain.Payment{
		ID:              uuid.New(),
		ReservationID:   input.ReservationID,
		DriverID:        driverID,
		Amount:          types.NewMoney(amount),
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
