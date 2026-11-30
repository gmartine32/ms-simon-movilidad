package clients

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type UpsertClientEndpointUseCaseImpl struct {
	Repo infrastructure.UpsertClientEndpointRepository
}

func (u *UpsertClientEndpointUseCaseImpl) ExecuteUseCase(ctx context.Context, endpoint entities.ClientEndpoint) (entities.ClientEndpoint, error) {
	return u.Repo.ExecuteImpl(ctx, endpoint)
}
