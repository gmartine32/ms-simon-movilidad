package devices

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type CreateDeviceUseCaseImpl struct {
	Repo infrastructure.CreateDeviceRepository
}

func (u *CreateDeviceUseCaseImpl) ExecuteUseCase(ctx context.Context, device entities.Device) (entities.Device, error) {
	return u.Repo.ExecuteImpl(ctx, device)
}
