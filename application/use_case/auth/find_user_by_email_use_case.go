package auth

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type FindUserByEmailUseCaseImpl struct {
	Repo infrastructure.FindUserByEmailRepository
}

func (u *FindUserByEmailUseCaseImpl) ExecuteUseCase(ctx context.Context, email string) (entities.User, error) {
	return u.Repo.ExecuteImpl(ctx, email)
}
