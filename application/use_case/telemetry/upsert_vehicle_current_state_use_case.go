package telemetry

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type UpsertVehicleCurrentStateUseCaseImpl struct {
	Repo infrastructure.UpsertVehicleCurrentStateRepository
}

func (u *UpsertVehicleCurrentStateUseCaseImpl) ExecuteUseCase(ctx context.Context, state entities.VehicleCurrentState) error {
	return u.Repo.ExecuteImpl(ctx, state)
}
