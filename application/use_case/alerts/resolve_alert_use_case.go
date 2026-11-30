package alerts

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
	"time"
)

type ResolveAlertUseCaseImpl struct {
	Repo infrastructure.ResolveAlertRepository
}

func (u *ResolveAlertUseCaseImpl) ExecuteUseCase(ctx context.Context, alertID string, resolvedAt time.Time) (entities.Alert, error) {
	return u.Repo.ExecuteImpl(ctx, alertID, resolvedAt)
}
