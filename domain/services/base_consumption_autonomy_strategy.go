package services

import (
	domain_errors "giandev/ms/domain/errors"
	"math"
)

type BaseConsumptionAutonomyStrategy struct{}

// Calculate computes autonomy_hours = current_fuel_liters / avg_consumption_lph.
func (s *BaseConsumptionAutonomyStrategy) Calculate(input FuelAutonomyInput) (FuelAutonomyResult, error) {
	if math.IsNaN(input.TankCapacityLiters) || math.IsInf(input.TankCapacityLiters, 0) || input.TankCapacityLiters <= 0 {
		return FuelAutonomyResult{}, domain_errors.ErrInvalidInput
	}
	if math.IsNaN(input.CurrentFuelLiters) || math.IsInf(input.CurrentFuelLiters, 0) || input.CurrentFuelLiters < 0 {
		return FuelAutonomyResult{}, domain_errors.ErrInvalidInput
	}
	if input.CurrentFuelLiters > input.TankCapacityLiters {
		return FuelAutonomyResult{}, domain_errors.ErrInvalidInput
	}

	fuelPct := (input.CurrentFuelLiters / input.TankCapacityLiters) * 100.0
	if input.CurrentFuelLiters == 0 {
		return FuelAutonomyResult{
			AutonomyHours:      0,
			EffectiveRateLPH:   input.AvgConsumptionLPH,
			HasSufficientData:  true,
			ShouldTriggerAlert: true,
			FuelPercentage:     0,
		}, nil
	}

	if math.IsNaN(input.AvgConsumptionLPH) || math.IsInf(input.AvgConsumptionLPH, 0) || input.AvgConsumptionLPH <= 0 {
		return FuelAutonomyResult{
			HasSufficientData:  false,
			ShouldTriggerAlert: false,
			FuelPercentage:     fuelPct,
		}, nil
	}

	autonomy := input.CurrentFuelLiters / input.AvgConsumptionLPH
	return FuelAutonomyResult{
		AutonomyHours:      autonomy,
		EffectiveRateLPH:   input.AvgConsumptionLPH,
		HasSufficientData:  true,
		ShouldTriggerAlert: autonomy < LowFuelAutonomyThresholdHours,
		FuelPercentage:     fuelPct,
	}, nil
}
