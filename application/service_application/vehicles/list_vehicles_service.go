package vehicles

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/use_case"
)

type ListVehiclesServiceImpl struct {
	ListVehiclesWithStateUseCase use_case.ListVehiclesWithStateUseCase
}

func (s *ListVehiclesServiceImpl) ExecuteService(ctx context.Context) ([]entities.VehicleWithState, error) {
	return s.ListVehiclesWithStateUseCase.ExecuteUseCase(ctx)
}
