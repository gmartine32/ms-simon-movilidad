package vehicles

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/ports/application/use_case"
	"strings"
)

type GetVehicleServiceImpl struct {
	GetVehicleWithStateUseCase use_case.GetVehicleWithStateUseCase
}

func (s *GetVehicleServiceImpl) ExecuteService(ctx context.Context, vehicleID string) (entities.VehicleWithState, error) {
	if strings.TrimSpace(vehicleID) == "" {
		return entities.VehicleWithState{}, domain_errors.ErrInvalidInput
	}
	return s.GetVehicleWithStateUseCase.ExecuteUseCase(ctx, vehicleID)
}
