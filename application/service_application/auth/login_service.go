package auth

import (
	"context"
	"errors"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/ports/application/use_case"
	"strings"
	"time"
)

type LoginServiceImpl struct {
	FindUserByEmailUseCase use_case.FindUserByEmailUseCase
	VerifyPasswordUseCase  use_case.VerifyPasswordUseCase
	GenerateTokenUseCase   use_case.GenerateTokenUseCase
	TokenTTL               time.Duration
	Issuer                 string
}

func (s *LoginServiceImpl) ExecuteService(ctx context.Context, email, password string) (entities.AuthResult, error) {
	trimmedEmail := strings.TrimSpace(strings.ToLower(email))
	if trimmedEmail == "" || password == "" {
		return entities.AuthResult{}, domain_errors.ErrInvalidCredentials
	}

	user, err := s.FindUserByEmailUseCase.ExecuteUseCase(ctx, trimmedEmail)
	if err != nil {
		if errors.Is(err, domain_errors.ErrNotFound) {
			return entities.AuthResult{}, domain_errors.ErrInvalidCredentials
		}
		return entities.AuthResult{}, err
	}
	if !user.IsActive {
		return entities.AuthResult{}, domain_errors.ErrForbidden
	}

	matched, err := s.VerifyPasswordUseCase.ExecuteUseCase(password, user.PasswordHash)
	if err != nil || !matched {
		return entities.AuthResult{}, domain_errors.ErrInvalidCredentials
	}

	ttl := s.TokenTTL
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	now := time.Now().UTC()
	expiresAt := now.Add(ttl)

	token, err := s.GenerateTokenUseCase.ExecuteUseCase(entities.AuthClaims{
		Subject:   user.ID,
		Email:     user.Email,
		Role:      user.Role,
		Issuer:    s.Issuer,
		IssuedAt:  now,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return entities.AuthResult{}, err
	}

	user.PasswordHash = ""
	return entities.AuthResult{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user,
	}, nil
}
