package telemetry_test

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
	"testing"
	"time"
)

func TestIngestTelemetryService_AlertCreationDeduplicationAndAutoResolve(t *testing.T) {
	fx := newTelemetryTestFixture()
	now := time.Now().UTC()

	// 1. Low fuel (6.7L / 11.2 L/h = 0.598h < 1h) triggers alert
	res1, err := fx.service.ExecuteService(context.Background(), entities.TelemetryReading{
		EventID:            "tel-eqm305-alert-1",
		DeviceCode:         "DEV-718462-RT39",
		Latitude:           4.6335,
		Longitude:          -74.1305,
		SpeedKmh:           32.8,
		FuelLevelLiters:    6.7,
		TemperatureCelsius: 84.3,
		RecordedAt:         now,
	})
	if err != nil || !res1.AlertTriggered || fx.createAlertUC.createdCount != 1 {
		t.Fatalf("expected 1 alert created, got res=%+v count=%d err=%v", res1, fx.createAlertUC.createdCount, err)
	}
	if fx.stateUC.lastState.HealthStatus != value_object.HealthStatusCriticalAlert {
		t.Errorf("expected CRITICAL_ALERT status, got %s", fx.stateUC.lastState.HealthStatus)
	}

	// 2. Subsequent low-fuel reading does NOT duplicate active alert
	res2, err := fx.service.ExecuteService(context.Background(), entities.TelemetryReading{
		EventID:            "tel-eqm305-alert-2",
		DeviceCode:         "DEV-718462-RT39",
		Latitude:           4.6340,
		Longitude:          -74.1310,
		SpeedKmh:           28.0,
		FuelLevelLiters:    5.5,
		TemperatureCelsius: 85.0,
		RecordedAt:         now.Add(time.Minute),
	})
	if err != nil || res2.AlertTriggered || fx.createAlertUC.createdCount != 1 {
		t.Fatalf("expected duplicate alert prevented, got res=%+v count=%d err=%v", res2, fx.createAlertUC.createdCount, err)
	}

	// 3. Refuel (65L / 11.2 L/h = 5.8h) resolves active alert automatically
	res3, err := fx.service.ExecuteService(context.Background(), entities.TelemetryReading{
		EventID:            "tel-eqm305-refuel-3",
		DeviceCode:         "DEV-718462-RT39",
		Latitude:           4.6350,
		Longitude:          -74.1320,
		SpeedKmh:           0,
		FuelLevelLiters:    65.0,
		TemperatureCelsius: 74.0,
		RecordedAt:         now.Add(2 * time.Minute),
	})
	if err != nil || !res3.AlertResolved || fx.resolveAlert.resolvedCount != 1 {
		t.Fatalf("expected active alert auto-resolved, got res=%+v resolved=%d err=%v", res3, fx.resolveAlert.resolvedCount, err)
	}
	if fx.stateUC.lastState.HealthStatus != value_object.HealthStatusNormal {
		t.Errorf("expected NORMAL status after refuel, got %s", fx.stateUC.lastState.HealthStatus)
	}
}
