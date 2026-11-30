package clients

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type ListClientEndpointsUseCaseImpl struct {
	Repo infrastructure.ListClientEndpointsRepository
}

func (u *ListClientEndpointsUseCaseImpl) ExecuteUseCase(ctx context.Context) ([]entities.ClientEndpoint, error) {
	return u.Repo.ExecuteImpl(ctx)
}
