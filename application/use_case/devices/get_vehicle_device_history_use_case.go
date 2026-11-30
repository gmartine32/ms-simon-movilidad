package devices

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type GetVehicleDeviceHistoryUseCaseImpl struct {
	Repo infrastructure.GetVehicleDeviceHistoryRepository
}

func (u *GetVehicleDeviceHistoryUseCaseImpl) ExecuteUseCase(ctx context.Context, vehicleID string) ([]entities.VehicleDeviceAssignment, error) {
	return u.Repo.ExecuteImpl(ctx, vehicleID)
}
