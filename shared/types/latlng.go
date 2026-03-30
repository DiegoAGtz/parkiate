package types

import (
	"github.com/shopspring/decimal"
)

type LatLng struct {
	Latitude  decimal.Decimal `json:"lat"`
	Longitude decimal.Decimal `json:"lng"`
}

func NewLatLng(lat, lng decimal.Decimal) LatLng {
	return LatLng{
		Latitude:  lat,
		Longitude: lng,
	}
}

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
