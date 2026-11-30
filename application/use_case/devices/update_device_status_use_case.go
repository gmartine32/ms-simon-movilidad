package devices

import (
	"context"
	"giandev/ms/domain/ports/infrastructure"
	"giandev/ms/domain/value_object"
	"time"
)

type UpdateDeviceStatusUseCaseImpl struct {
	Repo infrastructure.UpdateDeviceStatusRepository
}

func (u *UpdateDeviceStatusUseCaseImpl) ExecuteUseCase(ctx context.Context, deviceID string, status value_object.ConnectionStatus, lastSeen time.Time) error {
	return u.Repo.ExecuteImpl(ctx, deviceID, status, lastSeen)
}
