package alerts

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type CreateAlertUseCaseImpl struct {
	Repo infrastructure.CreateAlertRepository
}

func (u *CreateAlertUseCaseImpl) ExecuteUseCase(ctx context.Context, alert entities.Alert) (entities.Alert, error) {
	return u.Repo.ExecuteImpl(ctx, alert)
}
