package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/diegoagtz/parking/shared/infrastructure"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginOutput struct {
	Token        string         `json:"token"`
	RefreshToken string         `json:"refresh_token"`
	Driver       *domain.Driver `json:"driver"`
}

type LoginUseCase struct {
	userRepo    domain.UserRepository
	driverRepo  domain.DriverRepository
	jwtProvider *infrastructure.JWTProvider
}

func NewLoginUseCase(
	userRepo domain.UserRepository,
	driverRepo domain.DriverRepository,
	jwtProvider *infrastructure.JWTProvider,
) *LoginUseCase {
	return &LoginUseCase{
		userRepo:    userRepo,
		driverRepo:  driverRepo,
		jwtProvider: jwtProvider,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	user, err := uc.userRepo.FindByEmail(ctx, input.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	driver, err := uc.driverRepo.FindByUserID(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("login: find driver profile: %w", err)
	}

	token, err := uc.jwtProvider.GenerateToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("login: generate token: %w", err)
	}

	return &LoginOutput{
		Token:        token,
		RefreshToken: "mock_refresh_token", // Simplified for now
		Driver:       driver,
	}, nil
}
