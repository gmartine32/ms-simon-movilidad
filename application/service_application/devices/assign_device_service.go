package devices

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/ports/application/use_case"
	"strings"
	"time"
)

type AssignDeviceServiceImpl struct {
	GetVehicleByIDUseCase        use_case.GetVehicleByIDUseCase
	GetDeviceByCodeUseCase       use_case.GetDeviceByCodeUseCase
	AssignDeviceToVehicleUseCase use_case.AssignDeviceToVehicleUseCase
}

func (s *AssignDeviceServiceImpl) ExecuteService(ctx context.Context, vehicleID, deviceCodeOrID, reason string) (entities.VehicleDeviceAssignment, error) {
	if strings.TrimSpace(vehicleID) == "" || strings.TrimSpace(deviceCodeOrID) == "" {
		return entities.VehicleDeviceAssignment{}, domain_errors.ErrInvalidInput
	}

	if _, err := s.GetVehicleByIDUseCase.ExecuteUseCase(ctx, vehicleID); err != nil {
		return entities.VehicleDeviceAssignment{}, err
	}

	device, err := s.GetDeviceByCodeUseCase.ExecuteUseCase(ctx, strings.TrimSpace(deviceCodeOrID))
	if err != nil {
		return entities.VehicleDeviceAssignment{}, err
	}

	return s.AssignDeviceToVehicleUseCase.ExecuteUseCase(ctx, vehicleID, device.ID, strings.TrimSpace(reason), time.Now().UTC())
}
