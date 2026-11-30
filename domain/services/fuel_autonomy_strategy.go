package services

import "giandev/ms/domain/entities"

const LowFuelAutonomyThresholdHours = 1.0

type FuelAutonomyInput struct {
	TankCapacityLiters float64
	CurrentFuelLiters  float64
	AvgConsumptionLPH  float64
	RecentReadings     []entities.TelemetryReading
}

type FuelAutonomyResult struct {
	AutonomyHours      float64
	EffectiveRateLPH   float64
	HasSufficientData  bool
	ShouldTriggerAlert bool
	FuelPercentage     float64
}

type FuelAutonomyStrategy interface {
	Calculate(input FuelAutonomyInput) (FuelAutonomyResult, error)
}
