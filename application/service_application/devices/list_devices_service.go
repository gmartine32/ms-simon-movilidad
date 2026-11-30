package devices

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/use_case"
)

type ListDevicesServiceImpl struct {
	ListDevicesUseCase use_case.ListDevicesUseCase
}

func (s *ListDevicesServiceImpl) ExecuteService(ctx context.Context) ([]entities.Device, error) {
	return s.ListDevicesUseCase.ExecuteUseCase(ctx)
}
