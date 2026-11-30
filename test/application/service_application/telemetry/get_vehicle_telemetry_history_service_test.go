package telemetry_test

import (
	"context"
	telemetrySvc "giandev/ms/application/service_application/telemetry"
	"giandev/ms/domain/entities"
	"math"
	"testing"
	"time"
)

type stubGetVehicleWithStateUC struct{ data entities.VehicleWithState }

func (s *stubGetVehicleWithStateUC) ExecuteUseCase(_ context.Context, _ string) (entities.VehicleWithState, error) {
	return s.data, nil
}

type stubGetHistoryPointsUC struct {
	points []entities.TelemetryHistoryPoint
}

func (s *stubGetHistoryPointsUC) ExecuteUseCase(_ context.Context, _ string, _, _ time.Time, _ int) ([]entities.TelemetryHistoryPoint, error) {
	return s.points, nil
}

func TestGetVehicleTelemetryHistoryService_ComputesCriticalThreshold(t *testing.T) {
	now := time.Now().UTC()
	svc := &telemetrySvc.GetVehicleTelemetryHistoryServiceImpl{
		GetVehicleWithStateUseCase: &stubGetVehicleWithStateUC{
			data: entities.VehicleWithState{
				Vehicle: entities.Vehicle{
					ID:                 "d4a7b2c1-9e3f-4b5a-8c11-1f2e3d4c5b01",
					Plate:              "WNR-482",
					TankCapacityLiters: 100.0,
					AvgConsumptionLPH:  10.2,
				},
				ActiveDevice: &entities.Device{DeviceCode: "DEV-847291-XC54"},
			},
		},
		GetVehicleTelemetryHistoryUseCase: &stubGetHistoryPointsUC{
			points: []entities.TelemetryHistoryPoint{
				{RecordedAt: now.Add(-30 * time.Minute), SpeedKmh: 52.7, FuelLevelLiters: 71.1, FuelPercentage: 71.1, TemperatureCelsius: 78.8},
				{RecordedAt: now, SpeedKmh: 58.4, FuelLevelLiters: 68.3, FuelPercentage: 68.3, TemperatureCelsius: 79.1},
			},
		},
	}

	history, err := svc.ExecuteService(context.Background(), "d4a7b2c1-9e3f-4b5a-8c11-1f2e3d4c5b01", now.Add(-1*time.Hour), now, 500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(history.CriticalFuelThresholdLiters-10.2) > 1e-6 {
		t.Errorf("expected critical threshold 10.2L, got %.3f", history.CriticalFuelThresholdLiters)
	}
	if len(history.Points) != 2 || history.DeviceCode != "DEV-847291-XC54" {
		t.Errorf("unexpected history payload: %+v", history)
	}
}
