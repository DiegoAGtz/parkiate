package application

import (
	"context"
	"errors"

	"github.com/diegoagtz/parking/shared/infrastructure"
)

var ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")

type RefreshTokenInput struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type RefreshTokenOutput struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type RefreshTokenUseCase struct {
	jwtProvider *infrastructure.JWTProvider
}

func NewRefreshTokenUseCase(jwtProvider *infrastructure.JWTProvider) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{jwtProvider: jwtProvider}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, input RefreshTokenInput) (*RefreshTokenOutput, error) {
	// Simplified: refresh tokens are not yet persisted/validated server-side.
	// A full implementation would validate against a token store.
	if input.RefreshToken == "" {
		return nil, ErrInvalidRefreshToken
	}

	return nil, ErrNotImplemented
}
