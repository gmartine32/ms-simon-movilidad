package devices

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
	"time"
)

type AssignDeviceToVehicleUseCaseImpl struct {
	Repo infrastructure.AssignDeviceToVehicleRepository
}

func (u *AssignDeviceToVehicleUseCaseImpl) ExecuteUseCase(ctx context.Context, vehicleID, deviceID, reason string, assignedAt time.Time) (entities.VehicleDeviceAssignment, error) {
	return u.Repo.ExecuteImpl(ctx, vehicleID, deviceID, reason, assignedAt)
}
