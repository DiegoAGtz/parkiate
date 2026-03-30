package application

import (
	"context"
	"errors"
	"testing"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/diegoagtz/parking/shared/infrastructure"
)

func TestSignupUseCase_Execute(t *testing.T) {
	jwtProvider := infrastructure.NewJWTProvider("test-secret")

	validInput := SignupInput{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "securepassword",
	}

	tests := []struct {
		name        string
		userRepo    *stubUserRepo
		driverRepo  *stubDriverRepo
		wantErr     error
		wantSuccess bool
	}{
		{
			name:        "success: user and driver created, token returned",
			userRepo:    &stubUserRepo{},
			driverRepo:  &stubDriverRepo{},
			wantSuccess: true,
		},
		{
			name: "email already registered",
			userRepo: &stubUserRepo{
				findByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
					return &domain.User{Email: "test@example.com"}, nil
				},
			},
			driverRepo: &stubDriverRepo{},
			wantErr:    ErrEmailAlreadyRegistered,
		},
		{
			name: "user create fails",
			userRepo: &stubUserRepo{
				createFn: func(_ context.Context, _ *domain.User) error {
					return errors.New("db error")
				},
			},
			driverRepo: &stubDriverRepo{},
			wantErr:    errors.New("any"),
		},
		{
			name:     "driver create fails",
			userRepo: &stubUserRepo{},
			driverRepo: &stubDriverRepo{
				createFn: func(_ context.Context, _ *domain.Driver) error {
					return errors.New("db error")
				},
			},
			wantErr: errors.New("any"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewSignupUseCase(tt.userRepo, tt.driverRepo, jwtProvider)
			output, err := uc.Execute(context.Background(), validInput)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if errors.Is(tt.wantErr, ErrEmailAlreadyRegistered) {
					if !errors.Is(err, ErrEmailAlreadyRegistered) {
						t.Errorf("expected ErrEmailAlreadyRegistered, got %v", err)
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
				if output.Driver.Email != validInput.Email {
					t.Errorf("expected email %s, got %s", validInput.Email, output.Driver.Email)
				}
				if output.Driver.Name != validInput.Name {
					t.Errorf("expected name %s, got %s", validInput.Name, output.Driver.Name)
				}
			}
		})
	}
}
