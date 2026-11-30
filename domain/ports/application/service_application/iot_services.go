package service_application

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
	"time"
)

type LoginService interface {
	ExecuteService(ctx context.Context, email, password string) (entities.AuthResult, error)
}

type RegisterUserService interface {
	ExecuteService(ctx context.Context, email, fullName, plainPassword string, role value_object.Role) (entities.User, error)
}

type CreateVehicleService interface {
	ExecuteService(ctx context.Context, vehicle entities.Vehicle) (entities.Vehicle, error)
}

type ListVehiclesService interface {
	ExecuteService(ctx context.Context) ([]entities.VehicleWithState, error)
}

type GetVehicleService interface {
	ExecuteService(ctx context.Context, vehicleID string) (entities.VehicleWithState, error)
}

type CreateDeviceService interface {
	ExecuteService(ctx context.Context, device entities.Device) (entities.Device, error)
}

type ListDevicesService interface {
	ExecuteService(ctx context.Context) ([]entities.Device, error)
}

type AssignDeviceService interface {
	ExecuteService(ctx context.Context, vehicleID, deviceCodeOrID, reason string) (entities.VehicleDeviceAssignment, error)
}

type GetVehicleDeviceHistoryService interface {
	ExecuteService(ctx context.Context, vehicleID string) ([]entities.VehicleDeviceAssignment, error)
}

type IngestTelemetryService interface {
	ExecuteService(ctx context.Context, reading entities.TelemetryReading) (entities.TelemetryIngestResult, error)
}

type GetVehicleTelemetryHistoryService interface {
	ExecuteService(ctx context.Context, vehicleID string, from, to time.Time, limit int) (entities.TelemetryHistory, error)
}

type ListAlertsService interface {
	ExecuteService(ctx context.Context, statusFilter string) ([]entities.Alert, error)
}

type ResolveAlertService interface {
	ExecuteService(ctx context.Context, alertID string) (entities.Alert, error)
}

type RegisterClientEndpointService interface {
	ExecuteService(ctx context.Context, endpoint entities.ClientEndpoint) (entities.ClientEndpoint, error)
}

type ListClientEndpointsService interface {
	ExecuteService(ctx context.Context) ([]entities.ClientEndpoint, error)
}

type SendTargetedNotificationService interface {
	ExecuteService(ctx context.Context, notification entities.TargetedNotification) error
}
