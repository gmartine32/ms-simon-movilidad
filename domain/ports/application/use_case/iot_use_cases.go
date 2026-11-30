package use_case

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/events"
	"giandev/ms/domain/value_object"
	"time"
)

type FindUserByEmailUseCase interface {
	ExecuteUseCase(ctx context.Context, email string) (entities.User, error)
}

type CreateUserUseCase interface {
	ExecuteUseCase(ctx context.Context, user entities.User) (entities.User, error)
}

type HashPasswordUseCase interface {
	ExecuteUseCase(plainPassword string) (string, error)
}

type VerifyPasswordUseCase interface {
	ExecuteUseCase(plainPassword, encodedHash string) (bool, error)
}

type GenerateTokenUseCase interface {
	ExecuteUseCase(claims entities.AuthClaims) (string, error)
}

type PublishEventUseCase interface {
	ExecuteUseCase(event events.DomainEvent)
}

type CreateVehicleUseCase interface {
	ExecuteUseCase(ctx context.Context, vehicle entities.Vehicle) (entities.Vehicle, error)
}

type ListVehiclesWithStateUseCase interface {
	ExecuteUseCase(ctx context.Context) ([]entities.VehicleWithState, error)
}

type GetVehicleWithStateUseCase interface {
	ExecuteUseCase(ctx context.Context, vehicleID string) (entities.VehicleWithState, error)
}

type GetVehicleByIDUseCase interface {
	ExecuteUseCase(ctx context.Context, vehicleID string) (entities.Vehicle, error)
}

type CreateDeviceUseCase interface {
	ExecuteUseCase(ctx context.Context, device entities.Device) (entities.Device, error)
}

type ListDevicesUseCase interface {
	ExecuteUseCase(ctx context.Context) ([]entities.Device, error)
}

type GetDeviceByCodeUseCase interface {
	ExecuteUseCase(ctx context.Context, deviceCode string) (entities.Device, error)
}

type AssignDeviceToVehicleUseCase interface {
	ExecuteUseCase(ctx context.Context, vehicleID, deviceID, reason string, assignedAt time.Time) (entities.VehicleDeviceAssignment, error)
}

type GetVehicleDeviceHistoryUseCase interface {
	ExecuteUseCase(ctx context.Context, vehicleID string) ([]entities.VehicleDeviceAssignment, error)
}

type GetActiveAssignmentByDeviceUseCase interface {
	ExecuteUseCase(ctx context.Context, deviceID string) (entities.VehicleDeviceAssignment, error)
}

type UpdateDeviceStatusUseCase interface {
	ExecuteUseCase(ctx context.Context, deviceID string, status value_object.ConnectionStatus, lastSeen time.Time) error
}

type InsertTelemetryIdempotentUseCase interface {
	ExecuteUseCase(ctx context.Context, reading entities.TelemetryReading) (bool, error)
}

type GetRecentTelemetryUseCase interface {
	ExecuteUseCase(ctx context.Context, vehicleID string, limit int) ([]entities.TelemetryReading, error)
}

type UpsertVehicleCurrentStateUseCase interface {
	ExecuteUseCase(ctx context.Context, state entities.VehicleCurrentState) error
}

type GetVehicleTelemetryHistoryUseCase interface {
	ExecuteUseCase(ctx context.Context, vehicleID string, from, to time.Time, limit int) ([]entities.TelemetryHistoryPoint, error)
}

type GetActiveAlertByVehicleUseCase interface {
	ExecuteUseCase(ctx context.Context, vehicleID string, alertType value_object.AlertType) (*entities.Alert, error)
}

type CreateAlertUseCase interface {
	ExecuteUseCase(ctx context.Context, alert entities.Alert) (entities.Alert, error)
}

type ResolveAlertUseCase interface {
	ExecuteUseCase(ctx context.Context, alertID string, resolvedAt time.Time) (entities.Alert, error)
}

type ListAlertsUseCase interface {
	ExecuteUseCase(ctx context.Context, statusFilter string) ([]entities.Alert, error)
}

type UpsertClientEndpointUseCase interface {
	ExecuteUseCase(ctx context.Context, endpoint entities.ClientEndpoint) (entities.ClientEndpoint, error)
}

type ListClientEndpointsUseCase interface {
	ExecuteUseCase(ctx context.Context) ([]entities.ClientEndpoint, error)
}
