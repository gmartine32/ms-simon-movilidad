package vehicles

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type GetVehicleWithStateUseCaseImpl struct {
	Repo infrastructure.GetVehicleWithStateRepository
}

func (u *GetVehicleWithStateUseCaseImpl) ExecuteUseCase(ctx context.Context, vehicleID string) (entities.VehicleWithState, error) {
	return u.Repo.ExecuteImpl(ctx, vehicleID)
}
