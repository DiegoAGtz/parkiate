package application

import (
	"context"
	"errors"
	"testing"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/diegoagtz/parking/shared/infrastructure"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func TestLoginUseCase_Execute(t *testing.T) {
	jwtProvider := infrastructure.NewJWTProvider("test-secret")

	password := "securepassword"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)

	userID := uuid.New()
	validUser := &domain.User{
		ID:           userID,
		Name:         "Test User",
		Email:        "test@example.com",
		PasswordHash: string(hash),
	}

	validInput := LoginInput{
		Email:    "test@example.com",
		Password: password,
	}

	tests := []struct {
		name        string
		input       LoginInput
		userRepo    *stubUserRepo
		driverRepo  *stubDriverRepo
		wantErr     error
		wantSuccess bool
	}{
		{
			name:  "success: valid credentials return token and driver",
			input: validInput,
			userRepo: &stubUserRepo{
				findByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
					return validUser, nil
				},
			},
			driverRepo: &stubDriverRepo{
				findByUserIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Driver, error) {
					return &domain.Driver{ID: uuid.New(), UserID: userID, Email: "test@example.com"}, nil
				},
			},
			wantSuccess: true,
		},
		{
			name:  "user not found returns ErrInvalidCredentials",
			input: validInput,
			userRepo: &stubUserRepo{
				findByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
					return nil, domain.ErrNotFound
				},
			},
			driverRepo: &stubDriverRepo{},
			wantErr:    ErrInvalidCredentials,
		},
		{
			name: "wrong password returns ErrInvalidCredentials",
			input: LoginInput{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			userRepo: &stubUserRepo{
				findByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
					return validUser, nil
				},
			},
			driverRepo: &stubDriverRepo{},
			wantErr:    ErrInvalidCredentials,
		},
		{
			name:  "driver profile not found",
			input: validInput,
			userRepo: &stubUserRepo{
				findByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
					return validUser, nil
				},
			},
			driverRepo: &stubDriverRepo{
				findByUserIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Driver, error) {
					return nil, errors.New("driver not found")
				},
			},
			wantErr: errors.New("any"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewLoginUseCase(tt.userRepo, tt.driverRepo, jwtProvider)
			output, err := uc.Execute(context.Background(), tt.input)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if errors.Is(tt.wantErr, ErrInvalidCredentials) {
					if !errors.Is(err, ErrInvalidCredentials) {
						t.Errorf("expected ErrInvalidCredentials, got %v", err)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantSuccess {
				if output == nil {
					t.Fatal("expected output, got nil")
				}
				if output.Token == "" {
					t.Error("expected non-empty token")
				}
				if output.Driver == nil {
					t.Fatal("expected driver, got nil")
				}
			}
		})
	}
}
