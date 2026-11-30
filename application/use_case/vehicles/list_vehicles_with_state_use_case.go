package vehicles

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type ListVehiclesWithStateUseCaseImpl struct {
	Repo infrastructure.ListVehiclesWithStateRepository
}

func (u *ListVehiclesWithStateUseCaseImpl) ExecuteUseCase(ctx context.Context) ([]entities.VehicleWithState, error) {
	return u.Repo.ExecuteImpl(ctx)
}
