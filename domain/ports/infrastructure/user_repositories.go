package infrastructure

import (
	"context"
	"giandev/ms/domain/entities"
)

type FindUserByEmailRepository interface {
	ExecuteImpl(ctx context.Context, email string) (entities.User, error)
}

type CreateUserRepository interface {
	ExecuteImpl(ctx context.Context, user entities.User) (entities.User, error)
}
