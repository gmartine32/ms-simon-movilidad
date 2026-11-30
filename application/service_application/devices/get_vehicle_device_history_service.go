package devices

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/ports/application/use_case"
	"strings"
)

type GetVehicleDeviceHistoryServiceImpl struct {
	GetVehicleByIDUseCase          use_case.GetVehicleByIDUseCase
	GetVehicleDeviceHistoryUseCase use_case.GetVehicleDeviceHistoryUseCase
}

func (s *GetVehicleDeviceHistoryServiceImpl) ExecuteService(ctx context.Context, vehicleID string) ([]entities.VehicleDeviceAssignment, error) {
	if strings.TrimSpace(vehicleID) == "" {
		return nil, domain_errors.ErrInvalidInput
	}
	if _, err := s.GetVehicleByIDUseCase.ExecuteUseCase(ctx, vehicleID); err != nil {
		return nil, err
	}
	return s.GetVehicleDeviceHistoryUseCase.ExecuteUseCase(ctx, vehicleID)
}
