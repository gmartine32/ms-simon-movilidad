package services

import (
	domain_errors "giandev/ms/domain/errors"
	"math"
	"sort"
)

type RecentHistoryAutonomyStrategy struct {
	Fallback FuelAutonomyStrategy
}

// Calculate estimates fuel consumption rate from recent telemetry history (ignoring refuels)
// and falls back to the vehicle's configured average consumption when history is insufficient.
func (s *RecentHistoryAutonomyStrategy) Calculate(input FuelAutonomyInput) (FuelAutonomyResult, error) {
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

	if len(input.RecentReadings) >= 2 {
		sorted := make([]struct {
			sec  int64
			fuel float64
		}, len(input.RecentReadings))
		for i, r := range input.RecentReadings {
			sorted[i].sec = r.RecordedAt.UTC().Unix()
			sorted[i].fuel = r.FuelLevelLiters
		}
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].sec < sorted[j].sec })

		var totalConsumed float64
		var totalHours float64
		for i := 1; i < len(sorted); i++ {
			deltaSec := sorted[i].sec - sorted[i-1].sec
			deltaFuel := sorted[i-1].fuel - sorted[i].fuel
			if deltaSec > 0 && deltaFuel > 0 {
				totalConsumed += deltaFuel
				totalHours += float64(deltaSec) / 3600.0
			}
		}

		if totalHours > 0 && totalConsumed > 0 {
			rate := totalConsumed / totalHours
			autonomy := input.CurrentFuelLiters / rate
			return FuelAutonomyResult{
				AutonomyHours:      autonomy,
				EffectiveRateLPH:   rate,
				HasSufficientData:  true,
				ShouldTriggerAlert: autonomy < LowFuelAutonomyThresholdHours,
				FuelPercentage:     fuelPct,
			}, nil
		}
	}

	if s.Fallback != nil {
		return s.Fallback.Calculate(input)
	}
	return FuelAutonomyResult{
		HasSufficientData:  false,
		ShouldTriggerAlert: false,
		FuelPercentage:     fuelPct,
	}, nil
}
