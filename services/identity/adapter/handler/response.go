package handler

import (
	"time"

	"github.com/diegoagtz/parking/services/identity/application"
	identity_domain "github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

type DriverResponse struct {
	ID                   uuid.UUID `json:"id"`
	Name                 string    `json:"name"`
	Email                string    `json:"email"`
	Phone                *string   `json:"phone,omitempty"`
	NotificationsEnabled bool      `json:"notificationsEnabled"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

type PlateResponse struct {
	ID          uuid.UUID `json:"id"`
	PlateNumber string    `json:"plateNumber"`
	IsDefault   bool      `json:"isDefault"`
}

type AuthResponse struct {
	Token        string         `json:"token"`
	RefreshToken string         `json:"refreshToken"`
	Driver       DriverResponse `json:"driver"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

func toDriverResponse(d *identity_domain.Driver) DriverResponse {
	return DriverResponse{
		ID:                   d.ID,
		Name:                 d.Name,
		Email:                d.Email,
		Phone:                d.Phone,
		NotificationsEnabled: d.NotificationsEnabled,
		CreatedAt:            d.CreatedAt,
		UpdatedAt:            d.UpdatedAt,
	}
}

func toPlateResponse(p *identity_domain.Plate) PlateResponse {
	return PlateResponse{
		ID:          p.ID,
		PlateNumber: p.PlateNumber,
		IsDefault:   p.IsDefault,
	}
}

func toAuthResponse(o *application.LoginOutput) AuthResponse {
	return AuthResponse{
		Token:        o.Token,
		RefreshToken: o.RefreshToken,
		Driver:       toDriverResponse(o.Driver),
	}
}

func toRefreshTokenResponse(o *application.RefreshTokenOutput) RefreshTokenResponse {
	return RefreshTokenResponse{
		AccessToken:  o.AccessToken,
		RefreshToken: o.RefreshToken,
	}
}
