package devices

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/ports/application/use_case"
	"strings"
)

type CreateDeviceServiceImpl struct {
	CreateDeviceUseCase use_case.CreateDeviceUseCase
}

func (s *CreateDeviceServiceImpl) ExecuteService(ctx context.Context, device entities.Device) (entities.Device, error) {
	device.DeviceCode = strings.TrimSpace(device.DeviceCode)
	device.SerialNumber = strings.TrimSpace(device.SerialNumber)
	device.FirmwareVersion = strings.TrimSpace(device.FirmwareVersion)

	if device.DeviceCode == "" || device.SerialNumber == "" {
		return entities.Device{}, domain_errors.ErrInvalidInput
	}
	return s.CreateDeviceUseCase.ExecuteUseCase(ctx, device)
}
