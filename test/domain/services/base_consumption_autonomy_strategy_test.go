package services_test

import (
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/services"
	"math"
	"testing"
)

func TestBaseConsumptionAutonomyStrategy_Calculate(t *testing.T) {
	strategy := &services.BaseConsumptionAutonomyStrategy{}

	t.Run("healthy fuel level yields autonomy above 1 hour without alert", func(t *testing.T) {
		res, err := strategy.Calculate(services.FuelAutonomyInput{
			TankCapacityLiters: 100,
			CurrentFuelLiters:  68.3,
			AvgConsumptionLPH:  10.2,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.HasSufficientData || res.ShouldTriggerAlert || math.Abs(res.AutonomyHours-6.696078) > 1e-4 {
			t.Errorf("unexpected autonomy result: %+v", res)
		}
	})

	t.Run("low fuel below 1 hour autonomy triggers alert", func(t *testing.T) {
		res, err := strategy.Calculate(services.FuelAutonomyInput{
			TankCapacityLiters: 90,
			CurrentFuelLiters:  6.7,
			AvgConsumptionLPH:  11.2,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.HasSufficientData || !res.ShouldTriggerAlert || res.AutonomyHours >= 1.0 {
			t.Errorf("expected alert with <1h autonomy, got %+v", res)
		}
	})

	t.Run("zero consumption avoids division by zero and marks insufficient data", func(t *testing.T) {
		res, err := strategy.Calculate(services.FuelAutonomyInput{
			TankCapacityLiters: 120,
			CurrentFuelLiters:  48.0,
			AvgConsumptionLPH:  0,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.HasSufficientData || res.ShouldTriggerAlert {
			t.Errorf("expected insufficient data without alert, got %+v", res)
		}
	})

	t.Run("empty tank triggers alert immediately", func(t *testing.T) {
		res, err := strategy.Calculate(services.FuelAutonomyInput{
			TankCapacityLiters: 80,
			CurrentFuelLiters:  0,
			AvgConsumptionLPH:  9.6,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.HasSufficientData || !res.ShouldTriggerAlert || res.AutonomyHours != 0 {
			t.Errorf("expected 0h autonomy with alert, got %+v", res)
		}
	})

	t.Run("fuel above tank capacity returns ErrInvalidInput", func(t *testing.T) {
		_, err := strategy.Calculate(services.FuelAutonomyInput{
			TankCapacityLiters: 80,
			CurrentFuelLiters:  95.5,
			AvgConsumptionLPH:  9.6,
		})
		if err != domain_errors.ErrInvalidInput {
			t.Errorf("expected ErrInvalidInput, got %v", err)
		}
	})
}
