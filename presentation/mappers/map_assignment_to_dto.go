package mappers

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
)

func MapAssignmentToDto(a entities.VehicleDeviceAssignment, role value_object.Role) dtos.VehicleDeviceAssignmentDto {
	return dtos.VehicleDeviceAssignmentDto{
		ID:                a.ID,
		VehicleID:         a.VehicleID,
		DeviceID:          a.DeviceID,
		DeviceCode:        services.MaskDeviceCode(a.DeviceCode, role),
		AssignedAt:        a.AssignedAt,
		UnassignedAt:      a.UnassignedAt,
		ReplacementReason: a.ReplacementReason,
	}
}
