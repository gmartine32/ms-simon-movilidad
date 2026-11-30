package alerts

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
	"giandev/ms/domain/value_object"
)

type GetActiveAlertByVehicleUseCaseImpl struct {
	Repo infrastructure.GetActiveAlertByVehicleRepository
}

func (u *GetActiveAlertByVehicleUseCaseImpl) ExecuteUseCase(ctx context.Context, vehicleID string, alertType value_object.AlertType) (*entities.Alert, error) {
	return u.Repo.ExecuteImpl(ctx, vehicleID, alertType)
}
