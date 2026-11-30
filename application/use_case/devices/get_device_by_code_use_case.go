package devices

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type GetDeviceByCodeUseCaseImpl struct {
	Repo infrastructure.GetDeviceByCodeRepository
}

func (u *GetDeviceByCodeUseCaseImpl) ExecuteUseCase(ctx context.Context, deviceCode string) (entities.Device, error) {
	return u.Repo.ExecuteImpl(ctx, deviceCode)
}
