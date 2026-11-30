package telemetry

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type GetRecentTelemetryUseCaseImpl struct {
	Repo infrastructure.GetRecentTelemetryRepository
}

func (u *GetRecentTelemetryUseCaseImpl) ExecuteUseCase(ctx context.Context, vehicleID string, limit int) ([]entities.TelemetryReading, error) {
	return u.Repo.ExecuteImpl(ctx, vehicleID, limit)
}
