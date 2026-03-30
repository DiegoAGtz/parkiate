package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/diegoagtz/parking/shared/infrastructure"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var ErrEmailAlreadyRegistered = errors.New("email already registered")

type SignupInput struct {
	Name     string  `json:"name" binding:"required"`
	Email    string  `json:"email" binding:"required,email"`
	Phone    *string `json:"phone"`
	Password string  `json:"password" binding:"required,min=8"`
}

type SignupUseCase struct {
	userRepo    domain.UserRepository
	driverRepo  domain.DriverRepository
	jwtProvider *infrastructure.JWTProvider
}

func NewSignupUseCase(
	userRepo domain.UserRepository,
	driverRepo domain.DriverRepository,
	jwtProvider *infrastructure.JWTProvider,
) *SignupUseCase {
	return &SignupUseCase{
		userRepo:    userRepo,
		driverRepo:  driverRepo,
		jwtProvider: jwtProvider,
	}
}

func (uc *SignupUseCase) Execute(ctx context.Context, input SignupInput) (*LoginOutput, error) {
	existing, err := uc.userRepo.FindByEmail(ctx, input.Email)
	if err == nil && existing != nil {
		return nil, ErrEmailAlreadyRegistered
	}
	// If err is "not found", that's expected — proceed with signup.
	// Any other DB error was already returned by the repo layer and
	// will surface via the Create call below (unique constraint).

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("signup: hash password: %w", err)
	}

	user := &domain.User{
		ID:           uuid.New(),
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: string(hash),
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("signup: create user: %w", err)
	}

	driver := &domain.Driver{
		ID:                   uuid.New(),
		UserID:               user.ID,
		Name:                 input.Name,
		Email:                input.Email,
		Phone:                input.Phone,
		NotificationsEnabled: true,
	}

	if err := uc.driverRepo.Create(ctx, driver); err != nil {
		return nil, fmt.Errorf("signup: create driver: %w", err)
	}

	token, err := uc.jwtProvider.GenerateToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("signup: generate token: %w", err)
	}

	return &LoginOutput{
		Token:        token,
		RefreshToken: "mock_refresh_token",
		Driver:       driver,
	}, nil
}
