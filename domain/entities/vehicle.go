package entities

import (
	"giandev/ms/domain/value_object"
	"time"
)

type Vehicle struct {
	ID                 string
	Plate              string
	Brand              string
	Model              string
	Year               int
	TankCapacityLiters float64
	AvgConsumptionLPH  float64
	Status             string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type VehicleCurrentState struct {
	VehicleID              string
	DeviceID               string
	DeviceCode             string
	LastEventID            string
	Latitude               float64
	Longitude              float64
	SpeedKmh               float64
	FuelLevelLiters        float64
	FuelPercentage         float64
	TemperatureCelsius     float64
	EstimatedAutonomyHours *float64
	HealthStatus           value_object.HealthStatus
	RecordedAt             time.Time
	UpdatedAt              time.Time
}

type VehicleWithState struct {
	Vehicle      Vehicle
	ActiveDevice *Device
	CurrentState *VehicleCurrentState
}
