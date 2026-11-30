package devices

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type ListDevicesUseCaseImpl struct {
	Repo infrastructure.ListDevicesRepository
}

func (u *ListDevicesUseCaseImpl) ExecuteUseCase(ctx context.Context) ([]entities.Device, error) {
	return u.Repo.ExecuteImpl(ctx)
}
