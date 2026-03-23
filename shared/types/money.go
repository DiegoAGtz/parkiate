package types

import (
	"github.com/shopspring/decimal"
)

// Money represents a financial amount
type Money struct {
	decimal.Decimal
}

// NewMoney creates a new Money value from a decimal
func NewMoney(val decimal.Decimal) Money {
	return Money{val}
}

// NewMoneyFromString creates a new Money value from a string
func NewMoneyFromString(val string) (Money, error) {
	d, err := decimal.NewFromString(val)
	if err != nil {
		return Money{}, err
	}
	return Money{d}, nil
}

// NewMoneyFromFloat creates a new Money value from a float
func NewMoneyFromFloat(val float64) Money {
	return Money{decimal.NewFromFloat(val)}
}
