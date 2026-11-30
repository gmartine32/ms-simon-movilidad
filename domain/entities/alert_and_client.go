package entities

import (
	"giandev/ms/domain/value_object"
	"time"
)

type Alert struct {
	ID              string
	VehicleID       string
	DeviceID        string
	DeviceCode      string
	AlertType       value_object.AlertType
	Severity        value_object.AlertSeverity
	Status          value_object.AlertStatus
	Message         string
	AutonomyHours   float64
	FuelLevelLiters float64
	TriggeredAt     time.Time
	ResolvedAt      *time.Time
}

type ClientEndpoint struct {
	ID              string
	ClientID        string
	UserID          string
	ClientType      value_object.ClientType
	DeviceLabel     string
	IsActive        bool
	LastConnectedAt *time.Time
	VehicleIDs      []string
	DeviceIDs       []string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TargetedNotification struct {
	Title             string
	Message           string
	Severity          value_object.AlertSeverity
	VehicleID         string
	DeviceCode        string
	TargetClientIDs   []string
	TargetUserIDs     []string
	TargetClientTypes []value_object.ClientType
	CreatedAt         time.Time
}
