package devices

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type GetActiveAssignmentByDeviceUseCaseImpl struct {
	Repo infrastructure.GetActiveAssignmentByDeviceRepository
}

func (u *GetActiveAssignmentByDeviceUseCaseImpl) ExecuteUseCase(ctx context.Context, deviceID string) (entities.VehicleDeviceAssignment, error) {
	return u.Repo.ExecuteImpl(ctx, deviceID)
}
