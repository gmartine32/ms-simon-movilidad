package telemetry

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/infrastructure"
)

type InsertTelemetryIdempotentUseCaseImpl struct {
	Repo infrastructure.InsertTelemetryIdempotentRepository
}

func (u *InsertTelemetryIdempotentUseCaseImpl) ExecuteUseCase(ctx context.Context, reading entities.TelemetryReading) (bool, error) {
	return u.Repo.ExecuteImpl(ctx, reading)
}
