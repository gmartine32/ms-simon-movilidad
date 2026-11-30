package infrastructure

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
	"time"
)

type InsertTelemetryIdempotentRepository interface {
	ExecuteImpl(ctx context.Context, reading entities.TelemetryReading) (bool, error)
}

type GetRecentTelemetryRepository interface {
	ExecuteImpl(ctx context.Context, vehicleID string, limit int) ([]entities.TelemetryReading, error)
}

type UpsertVehicleCurrentStateRepository interface {
	ExecuteImpl(ctx context.Context, state entities.VehicleCurrentState) error
}

type GetVehicleTelemetryHistoryRepository interface {
	ExecuteImpl(ctx context.Context, vehicleID string, from, to time.Time, limit int) ([]entities.TelemetryHistoryPoint, error)
}

type GetActiveAlertByVehicleRepository interface {
	ExecuteImpl(ctx context.Context, vehicleID string, alertType value_object.AlertType) (*entities.Alert, error)
}

type CreateAlertRepository interface {
	ExecuteImpl(ctx context.Context, alert entities.Alert) (entities.Alert, error)
}

type ResolveAlertRepository interface {
	ExecuteImpl(ctx context.Context, alertID string, resolvedAt time.Time) (entities.Alert, error)
}

type ListAlertsRepository interface {
	ExecuteImpl(ctx context.Context, statusFilter string) ([]entities.Alert, error)
}

type UpsertClientEndpointRepository interface {
	ExecuteImpl(ctx context.Context, endpoint entities.ClientEndpoint) (entities.ClientEndpoint, error)
}

type ListClientEndpointsRepository interface {
	ExecuteImpl(ctx context.Context) ([]entities.ClientEndpoint, error)
}
