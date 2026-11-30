package vehicles

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type CreateVehicleUseCaseImpl struct {
	Repo infrastructure.CreateVehicleRepository
}

func (u *CreateVehicleUseCaseImpl) ExecuteUseCase(ctx context.Context, vehicle entities.Vehicle) (entities.Vehicle, error) {
	return u.Repo.ExecuteImpl(ctx, vehicle)
}
