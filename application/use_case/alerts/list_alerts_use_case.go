package alerts

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type ListAlertsUseCaseImpl struct {
	Repo infrastructure.ListAlertsRepository
}

func (u *ListAlertsUseCaseImpl) ExecuteUseCase(ctx context.Context, statusFilter string) ([]entities.Alert, error) {
	return u.Repo.ExecuteImpl(ctx, statusFilter)
}
