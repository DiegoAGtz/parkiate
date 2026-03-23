package booking

import (
	"testing"
	"time"

	"github.com/diegoagtz/parking/services/booking/application"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/shopspring/decimal"
)

func TestCalculatePrice(t *testing.T) {
	uc := application.NewCreateReservationUseCase(nil, nil)

	dailyRate, _ := types.NewMoneyFromString("24.00")
	
	tests := []struct {
		name     string
		checkIn  time.Time
		checkOut time.Time
		expected string
	}{
		{
			name:     "24 hours",
			checkIn:  time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			checkOut: time.Date(2023, 1, 2, 10, 0, 0, 0, time.UTC),
			expected: "24.00",
		},
		{
			name:     "12 hours",
			checkIn:  time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			checkOut: time.Date(2023, 1, 1, 22, 0, 0, 0, time.UTC),
			expected: "12.00",
		},
		{
			name:     "48 hours",
			checkIn:  time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			checkOut: time.Date(2023, 1, 3, 10, 0, 0, 0, time.UTC),
			expected: "48.00",
		},
		{
			name:     "1.5 days",
			checkIn:  time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			checkOut: time.Date(2023, 1, 2, 22, 0, 0, 0, time.UTC),
			expected: "36.00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := uc.CalculatePrice(dailyRate, tt.checkIn, tt.checkOut)
			expected, _ := decimal.NewFromString(tt.expected)
			if !result.Equal(expected) {
				t.Errorf("expected %s, got %s", tt.expected, result.String())
			}
		})
	}
}
