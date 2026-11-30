package telemetry

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
	"time"
)

type GetVehicleTelemetryHistoryUseCaseImpl struct {
	Repo infrastructure.GetVehicleTelemetryHistoryRepository
}

func (u *GetVehicleTelemetryHistoryUseCaseImpl) ExecuteUseCase(ctx context.Context, vehicleID string, from, to time.Time, limit int) ([]entities.TelemetryHistoryPoint, error) {
	return u.Repo.ExecuteImpl(ctx, vehicleID, from, to, limit)
}
