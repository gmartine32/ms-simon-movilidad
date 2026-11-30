package auth

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/ports/application/use_case"
	"giandev/ms/domain/value_object"
	"strings"
)

type RegisterUserServiceImpl struct {
	HashPasswordUseCase use_case.HashPasswordUseCase
	CreateUserUseCase   use_case.CreateUserUseCase
}

func (s *RegisterUserServiceImpl) ExecuteService(ctx context.Context, email, fullName, plainPassword string, role value_object.Role) (entities.User, error) {
	trimmedEmail := strings.TrimSpace(strings.ToLower(email))
	trimmedName := strings.TrimSpace(fullName)
	if trimmedEmail == "" || trimmedName == "" || len(plainPassword) < 8 || !role.IsValid() {
		return entities.User{}, domain_errors.ErrInvalidInput
	}

	hash, err := s.HashPasswordUseCase.ExecuteUseCase(plainPassword)
	if err != nil {
		return entities.User{}, err
	}

	created, err := s.CreateUserUseCase.ExecuteUseCase(ctx, entities.User{
		Email:        trimmedEmail,
		FullName:     trimmedName,
		PasswordHash: hash,
		Role:         role,
		IsActive:     true,
	})
	if err != nil {
		return entities.User{}, err
	}

	created.PasswordHash = ""
	return created, nil
}
