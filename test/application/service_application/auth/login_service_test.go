package auth_test

import (
	"context"
	authSvc "giandev/ms/application/service_application/auth"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/value_object"
	"testing"
	"time"
)

type mockFindUserByEmailUC struct {
	users map[string]entities.User
}

func (m *mockFindUserByEmailUC) ExecuteUseCase(_ context.Context, email string) (entities.User, error) {
	u, ok := m.users[email]
	if !ok {
		return entities.User{}, domain_errors.ErrNotFound
	}
	return u, nil
}

type mockVerifyPasswordUC struct {
	validPassword string
}

func (m *mockVerifyPasswordUC) ExecuteUseCase(plain, _ string) (bool, error) {
	return plain == m.validPassword, nil
}

type mockGenerateTokenUC struct{}

func (m *mockGenerateTokenUC) ExecuteUseCase(claims entities.AuthClaims) (string, error) {
	return "mock-jwt-for-" + claims.Subject, nil
}

func TestLoginService_ExecuteService_SuccessAndFailures(t *testing.T) {
	svc := &authSvc.LoginServiceImpl{
		FindUserByEmailUseCase: &mockFindUserByEmailUC{
			users: map[string]entities.User{
				"admin@simonmovilidad.com": {
					ID:           "a3f1c8d2-7b4e-4c9a-9f12-8e4b6c1d9a01",
					Email:        "admin@simonmovilidad.com",
					FullName:     "Laura Mendoza Vargas",
					PasswordHash: "$argon2id$mock",
					Role:         value_object.RoleAdmin,
					IsActive:     true,
				},
				"inactive@simonmovilidad.com": {
					ID:       "b7d4e2a9-3c1f-4e8b-8a56-2f9c7d3e1b99",
					Email:    "inactive@simonmovilidad.com",
					Role:     value_object.RoleOperator,
					IsActive: false,
				},
			},
		},
		VerifyPasswordUseCase: &mockVerifyPasswordUC{validPassword: "Admin123!"},
		GenerateTokenUseCase:  &mockGenerateTokenUC{},
		TokenTTL:              24 * time.Hour,
		Issuer:                "ms-simon-movilidad",
	}

	t.Run("valid credentials return token and strip password hash", func(t *testing.T) {
		res, err := svc.ExecuteService(context.Background(), "admin@simonmovilidad.com", "Admin123!")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Token == "" || res.User.PasswordHash != "" || res.User.Role != value_object.RoleAdmin {
			t.Fatalf("unexpected auth result: %+v", res)
		}
	})

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		_, err := svc.ExecuteService(context.Background(), "admin@simonmovilidad.com", "WrongPass!")
		if err != domain_errors.ErrInvalidCredentials {
			t.Errorf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("inactive user returns ErrForbidden", func(t *testing.T) {
		_, err := svc.ExecuteService(context.Background(), "inactive@simonmovilidad.com", "Admin123!")
		if err != domain_errors.ErrForbidden {
			t.Errorf("expected ErrForbidden, got %v", err)
		}
	})
}
