package events

import (
	"giandev/ms/domain/value_object"
	"time"
)

type EventType string

const (
	EventTypeTelemetryRecorded    EventType = "telemetry_update"
	EventTypeAlertTriggered       EventType = "alert_triggered"
	EventTypeAlertResolved        EventType = "alert_resolved"
	EventTypeDeviceStatusChanged  EventType = "device_status"
	EventTypeNotificationDispatch EventType = "notification"
)

type EventTarget struct {
	AdminOnly   bool
	VehicleID   string
	DeviceID    string
	ClientIDs   []string
	UserIDs     []string
	ClientTypes []value_object.ClientType
}

type DomainEvent struct {
	Type       EventType
	OccurredAt time.Time
	Target     EventTarget
	Payload    any
}

type TelemetryRecordedPayload struct {
	EventID                string
	VehicleID              string
	DeviceID               string
	DeviceCode             string
	Latitude               float64
	Longitude              float64
	SpeedKmh               float64
	FuelLevelLiters        float64
	FuelPercentage         float64
	TemperatureCelsius     float64
	EstimatedAutonomyHours *float64
	HealthStatus           value_object.HealthStatus
	RecordedAt             time.Time
}

type AlertEventPayload struct {
	AlertID         string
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

type DeviceStatusPayload struct {
	DeviceID         string
	DeviceCode       string
	VehicleID        string
	ConnectionStatus value_object.ConnectionStatus
	LastSeenAt       time.Time
}

type NotificationPayload struct {
	Title      string
	Message    string
	Severity   value_object.AlertSeverity
	VehicleID  string
	DeviceCode string
	CreatedAt  time.Time
}
