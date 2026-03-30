package application

import (
	"context"
)

type AppleSignInInput struct {
	IdentityToken     string  `json:"identityToken" binding:"required"`
	AuthorizationCode string  `json:"authorizationCode" binding:"required"`
	FullName          *string `json:"fullName"`
}

type AppleSignInUseCase struct{}

func NewAppleSignInUseCase() *AppleSignInUseCase {
	return &AppleSignInUseCase{}
}

func (uc *AppleSignInUseCase) Execute(ctx context.Context, input AppleSignInInput) (*LoginOutput, error) {
	return nil, ErrNotImplemented
}
