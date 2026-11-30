package vehicles

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type GetVehicleByIDUseCaseImpl struct {
	Repo infrastructure.GetVehicleByIDRepository
}

func (u *GetVehicleByIDUseCaseImpl) ExecuteUseCase(ctx context.Context, vehicleID string) (entities.Vehicle, error) {
	return u.Repo.ExecuteImpl(ctx, vehicleID)
}
