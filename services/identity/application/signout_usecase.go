package application

import (
	"context"
)

type SignOutInput struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type SignOutUseCase struct{}

func NewSignOutUseCase() *SignOutUseCase {
	return &SignOutUseCase{}
}

// Execute invalidates the refresh token. Full implementation requires a token blacklist store.
func (uc *SignOutUseCase) Execute(ctx context.Context, input SignOutInput) error {
	// Stub: token revocation not yet implemented server-side.
	return nil
}
