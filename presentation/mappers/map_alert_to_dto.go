package mappers

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
)

func MapAlertToDto(a entities.Alert, role value_object.Role) dtos.AlertDto {
	return dtos.AlertDto{
		ID:              a.ID,
		VehicleID:       a.VehicleID,
		DeviceID:        a.DeviceID,
		DeviceCode:      services.MaskDeviceCode(a.DeviceCode, role),
		AlertType:       string(a.AlertType),
		Severity:        string(a.Severity),
		Status:          string(a.Status),
		Message:         a.Message,
		AutonomyHours:   a.AutonomyHours,
		FuelLevelLiters: a.FuelLevelLiters,
		TriggeredAt:     a.TriggeredAt,
		ResolvedAt:      a.ResolvedAt,
	}
}
