package mappers

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
)

func MapDeviceToDto(device entities.Device, role value_object.Role) dtos.DeviceDto {
	return dtos.DeviceDto{
		ID:               device.ID,
		DeviceCode:       services.MaskDeviceCode(device.DeviceCode, role),
		SerialNumber:     device.SerialNumber,
		FirmwareVersion:  device.FirmwareVersion,
		ConnectionStatus: string(device.ConnectionStatus),
		LastSeenAt:       device.LastSeenAt,
	}
}
