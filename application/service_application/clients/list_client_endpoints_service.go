package clients

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/use_case"
)

type ListClientEndpointsServiceImpl struct {
	ListClientEndpointsUseCase use_case.ListClientEndpointsUseCase
}

func (s *ListClientEndpointsServiceImpl) ExecuteService(ctx context.Context) ([]entities.ClientEndpoint, error) {
	return s.ListClientEndpointsUseCase.ExecuteUseCase(ctx)
}
