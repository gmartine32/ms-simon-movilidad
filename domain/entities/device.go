package entities

import (
	"giandev/ms/domain/value_object"
	"time"
)

type Device struct {
	ID               string
	DeviceCode       string
	SerialNumber     string
	FirmwareVersion  string
	ConnectionStatus value_object.ConnectionStatus
	LastSeenAt       *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type VehicleDeviceAssignment struct {
	ID                string
	VehicleID         string
	DeviceID          string
	DeviceCode        string
	AssignedAt        time.Time
	UnassignedAt      *time.Time
	ReplacementReason string
}
