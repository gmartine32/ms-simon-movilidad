package services

import "giandev/ms/domain/value_object"

func EvaluateHealthStatus(autonomyHours *float64, fuelPercentage float64, alertActive bool) value_object.HealthStatus {
	if alertActive || (autonomyHours != nil && *autonomyHours < LowFuelAutonomyThresholdHours) {
		return value_object.HealthStatusCriticalAlert
	}
	if (autonomyHours != nil && *autonomyHours < 2.0) || fuelPercentage <= 20.0 {
		return value_object.HealthStatusLowFuel
	}
	return value_object.HealthStatusNormal
}
