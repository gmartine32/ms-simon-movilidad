package auth

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type GenerateTokenUseCaseImpl struct {
	Repo infrastructure.TokenGenerator
}

func (u *GenerateTokenUseCaseImpl) ExecuteUseCase(claims entities.AuthClaims) (string, error) {
	return u.Repo.ExecuteImpl(claims)
}
