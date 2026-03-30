package domain

import (
	"time"

	"github.com/google/uuid"
)

type PaymentMethodType string

const (
	PaymentMethodTypeCard      PaymentMethodType = "card"
	PaymentMethodTypeApplePay  PaymentMethodType = "apple_pay"
	PaymentMethodTypeGooglePay PaymentMethodType = "google_pay"
)

// PaymentMethod represents tokenized payment data associated with a driver
type PaymentMethod struct {
	ID            uuid.UUID
	DriverID      uuid.UUID
	Type          PaymentMethodType
	ProviderToken string
	LastFour      *string
	Brand         *string
	IsDefault     bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
