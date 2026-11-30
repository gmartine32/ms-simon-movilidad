package alerts

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/use_case"
)

type ListAlertsServiceImpl struct {
	ListAlertsUseCase use_case.ListAlertsUseCase
}

func (s *ListAlertsServiceImpl) ExecuteService(ctx context.Context, statusFilter string) ([]entities.Alert, error) {
	return s.ListAlertsUseCase.ExecuteUseCase(ctx, statusFilter)
}
