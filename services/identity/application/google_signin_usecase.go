package application

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("not implemented")

type GoogleSignInInput struct {
	IDToken string `json:"idToken" binding:"required"`
}

type GoogleSignInUseCase struct{}

func NewGoogleSignInUseCase() *GoogleSignInUseCase {
	return &GoogleSignInUseCase{}
}

func (uc *GoogleSignInUseCase) Execute(ctx context.Context, input GoogleSignInInput) (*LoginOutput, error) {
	return nil, ErrNotImplemented
}
