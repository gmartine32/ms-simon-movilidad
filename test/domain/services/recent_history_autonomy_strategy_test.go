package services_test

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/services"
	"math"
	"testing"
	"time"
)

func TestRecentHistoryAutonomyStrategy_Calculate(t *testing.T) {
	base := &services.BaseConsumptionAutonomyStrategy{}
	strategy := &services.RecentHistoryAutonomyStrategy{Fallback: base}
	now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)

	t.Run("computes real consumption rate from history while ignoring refuel spike", func(t *testing.T) {
		res, err := strategy.Calculate(services.FuelAutonomyInput{
			TankCapacityLiters: 180,
			CurrentFuelLiters:  10.0,
			AvgConsumptionLPH:  8.0, // fallback would say 1.25h (no alert)
			RecentReadings: []entities.TelemetryReading{
				{EventID: "tel-lkd628-1", FuelLevelLiters: 25.0, RecordedAt: now.Add(-2 * time.Hour)},
				{EventID: "tel-lkd628-2", FuelLevelLiters: 60.0, RecordedAt: now.Add(-1 * time.Hour)}, // refuel ignored
				{EventID: "tel-lkd628-3", FuelLevelLiters: 40.0, RecordedAt: now},                     // 20 L/h consumed
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.HasSufficientData || !res.ShouldTriggerAlert || math.Abs(res.AutonomyHours-0.5) > 1e-6 {
			t.Errorf("expected 0.5h autonomy and alert, got %+v", res)
		}
	})

	t.Run("falls back to base consumption when recent history has fewer than 2 readings", func(t *testing.T) {
		res, err := strategy.Calculate(services.FuelAutonomyInput{
			TankCapacityLiters: 100,
			CurrentFuelLiters:  20.4,
			AvgConsumptionLPH:  10.2,
			RecentReadings: []entities.TelemetryReading{
				{EventID: "tel-wnr482-1", FuelLevelLiters: 20.4, RecordedAt: now},
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.HasSufficientData || res.ShouldTriggerAlert || math.Abs(res.AutonomyHours-2.0) > 1e-6 {
			t.Errorf("expected 2.0h fallback autonomy, got %+v", res)
		}
	})
}
