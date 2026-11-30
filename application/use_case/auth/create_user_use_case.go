package auth

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type CreateUserUseCaseImpl struct {
	Repo infrastructure.CreateUserRepository
}

func (u *CreateUserUseCaseImpl) ExecuteUseCase(ctx context.Context, user entities.User) (entities.User, error) {
	return u.Repo.ExecuteImpl(ctx, user)
}
