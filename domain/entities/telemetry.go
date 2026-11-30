package entities

import (
	"giandev/ms/domain/value_object"
	"time"
)

type TelemetryReading struct {
	ID                 int64
	EventID            string
	DeviceID           string
	DeviceCode         string
	VehicleID          string
	Latitude           float64
	Longitude          float64
	SpeedKmh           float64
	FuelLevelLiters    float64
	TemperatureCelsius float64
	RecordedAt         time.Time
	IngestedAt         time.Time
}

type TelemetryIngestResult struct {
	EventID                string
	Duplicate              bool
	VehicleID              string
	DeviceCode             string
	EstimatedAutonomyHours *float64
	FuelPercentage         float64
	HealthStatus           value_object.HealthStatus
	AlertTriggered         bool
	AlertResolved          bool
	Alert                  *Alert
}

type TelemetryHistoryPoint struct {
	RecordedAt         time.Time
	Latitude           float64
	Longitude          float64
	SpeedKmh           float64
	FuelLevelLiters    float64
	FuelPercentage     float64
	TemperatureCelsius float64
}

type TelemetryHistory struct {
	VehicleID                   string
	DeviceCode                  string
	TankCapacityLiters          float64
	AvgConsumptionLPH           float64
	CriticalFuelThresholdLiters float64
	From                        time.Time
	To                          time.Time
	Points                      []TelemetryHistoryPoint
}
