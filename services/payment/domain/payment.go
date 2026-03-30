package domain

import (
	"time"

	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusSucceeded PaymentStatus = "succeeded"
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusFailed    PaymentStatus = "failed"
)

// Payment represents a payment transaction for a reservation
type Payment struct {
	ID              uuid.UUID
	ReservationID   uuid.UUID
	DriverID        uuid.UUID
	Amount          types.Money
	Currency        string
	Status          PaymentStatus
	Method          string
	PaymentMethodID *uuid.UUID
	WalletToken     *string
	CreatedAt       time.Time
}
