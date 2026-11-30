package telemetry

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/ports/application/use_case"
	"giandev/ms/domain/services"
	"strings"
	"time"
)

type GetVehicleTelemetryHistoryServiceImpl struct {
	GetVehicleWithStateUseCase        use_case.GetVehicleWithStateUseCase
	GetVehicleTelemetryHistoryUseCase use_case.GetVehicleTelemetryHistoryUseCase
}

func (s *GetVehicleTelemetryHistoryServiceImpl) ExecuteService(ctx context.Context, vehicleID string, from, to time.Time, limit int) (entities.TelemetryHistory, error) {
	if strings.TrimSpace(vehicleID) == "" || from.After(to) {
		return entities.TelemetryHistory{}, domain_errors.ErrInvalidInput
	}

	vehicleState, err := s.GetVehicleWithStateUseCase.ExecuteUseCase(ctx, vehicleID)
	if err != nil {
		return entities.TelemetryHistory{}, err
	}

	points, err := s.GetVehicleTelemetryHistoryUseCase.ExecuteUseCase(ctx, vehicleID, from.UTC(), to.UTC(), limit)
	if err != nil {
		return entities.TelemetryHistory{}, err
	}

	var deviceCode string
	if vehicleState.ActiveDevice != nil {
		deviceCode = vehicleState.ActiveDevice.DeviceCode
	}

	thresholdLiters := vehicleState.Vehicle.AvgConsumptionLPH * services.LowFuelAutonomyThresholdHours
	if thresholdLiters > vehicleState.Vehicle.TankCapacityLiters {
		thresholdLiters = vehicleState.Vehicle.TankCapacityLiters
	}

	return entities.TelemetryHistory{
		VehicleID:                   vehicleState.Vehicle.ID,
		DeviceCode:                  deviceCode,
		TankCapacityLiters:          vehicleState.Vehicle.TankCapacityLiters,
		AvgConsumptionLPH:           vehicleState.Vehicle.AvgConsumptionLPH,
		CriticalFuelThresholdLiters: thresholdLiters,
		From:                        from.UTC(),
		To:                          to.UTC(),
		Points:                      points,
	}, nil
}
