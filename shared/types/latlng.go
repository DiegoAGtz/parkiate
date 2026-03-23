package types

import (
	"github.com/shopspring/decimal"
)

// LatLng represents a geographical coordinate
type LatLng struct {
	Latitude  decimal.Decimal
	Longitude decimal.Decimal
}

// NewLatLng creates a new LatLng coordinate
func NewLatLng(lat, lng decimal.Decimal) LatLng {
	return LatLng{
		Latitude:  lat,
		Longitude: lng,
	}
}

// NewLatLngFromStrings creates a new LatLng from strings
func NewLatLngFromStrings(latStr, lngStr string) (LatLng, error) {
	lat, err := decimal.NewFromString(latStr)
	if err != nil {
		return LatLng{}, err
	}
	lng, err := decimal.NewFromString(lngStr)
	if err != nil {
		return LatLng{}, err
	}
	return LatLng{Latitude: lat, Longitude: lng}, nil
}
