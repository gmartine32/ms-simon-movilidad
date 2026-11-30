package mappers

import (
	"database/sql"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
	"time"
)

type AlertRow struct {
	ID              string
	VehicleID       string
	DeviceID        string
	DeviceCode      string
	AlertType       string
	Severity        string
	Status          string
	Message         string
	AutonomyHours   float64
	FuelLevelLiters float64
	TriggeredAt     time.Time
	ResolvedAt      sql.NullTime
}

func MapAlertRowToEntity(row AlertRow) entities.Alert {
	var resolvedAt *time.Time
	if row.ResolvedAt.Valid {
		t := row.ResolvedAt.Time.UTC()
		resolvedAt = &t
	}
	return entities.Alert{
		ID:              row.ID,
		VehicleID:       row.VehicleID,
		DeviceID:        row.DeviceID,
		DeviceCode:      row.DeviceCode,
		AlertType:       value_object.AlertType(row.AlertType),
		Severity:        value_object.AlertSeverity(row.Severity),
		Status:          value_object.AlertStatus(row.Status),
		Message:         row.Message,
		AutonomyHours:   row.AutonomyHours,
		FuelLevelLiters: row.FuelLevelLiters,
		TriggeredAt:     row.TriggeredAt.UTC(),
		ResolvedAt:      resolvedAt,
	}
}
