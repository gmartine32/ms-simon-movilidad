package security_test

import (
	"encoding/base64"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/value_object"
	"giandev/ms/infrastructure/security"
	"strings"
	"testing"
	"time"
)

func TestJWTHS256Token_GenerateAndValidate(t *testing.T) {
	secret := []byte("simon-movilidad-jwt-test-secret-32b!")
	generator := &security.JWTGeneratorHS256Impl{Secret: secret}
	validator := &security.JWTValidatorHS256Impl{Secret: secret}

	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	claims := entities.AuthClaims{
		Subject:   "a3f1c8d2-7b4e-4c9a-9f12-8e4b6c1d9a01",
		Email:     "admin@simonmovilidad.com",
		Role:      value_object.RoleAdmin,
		Issuer:    "ms-simon-movilidad",
		IssuedAt:  now,
		ExpiresAt: now.Add(24 * time.Hour),
	}

	token, err := generator.ExecuteImpl(claims)
	if err != nil {
		t.Fatalf("generate token error: %v", err)
	}

	t.Run("valid token parses claims accurately", func(t *testing.T) {
		parsed, err := validator.ExecuteImpl(token, now.Add(30*time.Minute))
		if err != nil {
			t.Fatalf("validate token error: %v", err)
		}
		if parsed.Subject != claims.Subject || parsed.Email != claims.Email || parsed.Role != value_object.RoleAdmin {
			t.Errorf("unexpected parsed claims: %+v", parsed)
		}
	})

	t.Run("expired token returns ErrTokenExpired", func(t *testing.T) {
		_, err := validator.ExecuteImpl(token, now.Add(25*time.Hour))
		if err != domain_errors.ErrTokenExpired {
			t.Errorf("expected ErrTokenExpired, got %v", err)
		}
	})

	t.Run("tampered signature returns ErrTokenInvalid", func(t *testing.T) {
		parts := strings.Split(token, ".")
		tampered := parts[0] + "." + parts[1] + "." + base64.RawURLEncoding.EncodeToString([]byte("forged-signature"))
		_, err := validator.ExecuteImpl(tampered, now.Add(time.Minute))
		if err != domain_errors.ErrTokenInvalid {
			t.Errorf("expected ErrTokenInvalid, got %v", err)
		}
	})

	t.Run("algorithm none header is rejected", func(t *testing.T) {
		noneHeader := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
		parts := strings.Split(token, ".")
		forged := noneHeader + "." + parts[1] + "."
		_, err := validator.ExecuteImpl(forged, now.Add(time.Minute))
		if err != domain_errors.ErrTokenInvalid {
			t.Errorf("expected ErrTokenInvalid for alg=none, got %v", err)
		}
	})
}
