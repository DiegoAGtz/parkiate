package types

import (
	"github.com/shopspring/decimal"
)

type Money struct {
	decimal.Decimal
}

func NewMoney(val decimal.Decimal) Money {
	return Money{val}
}

func NewMoneyFromString(val string) (Money, error) {
	d, err := decimal.NewFromString(val)
	if err != nil {
		return Money{}, err
	}
	return Money{d}, nil
}

func NewMoneyFromFloat(val float64) Money {
	return Money{decimal.NewFromFloat(val)}
}
