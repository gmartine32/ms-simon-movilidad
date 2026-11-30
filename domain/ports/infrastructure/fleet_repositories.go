package infrastructure

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
	"time"
)

type CreateVehicleRepository interface {
	ExecuteImpl(ctx context.Context, vehicle entities.Vehicle) (entities.Vehicle, error)
}

type ListVehiclesWithStateRepository interface {
	ExecuteImpl(ctx context.Context) ([]entities.VehicleWithState, error)
}

type GetVehicleWithStateRepository interface {
	ExecuteImpl(ctx context.Context, vehicleID string) (entities.VehicleWithState, error)
}

type GetVehicleByIDRepository interface {
	ExecuteImpl(ctx context.Context, vehicleID string) (entities.Vehicle, error)
}

type CreateDeviceRepository interface {
	ExecuteImpl(ctx context.Context, device entities.Device) (entities.Device, error)
}

type ListDevicesRepository interface {
	ExecuteImpl(ctx context.Context) ([]entities.Device, error)
}

type GetDeviceByCodeRepository interface {
	ExecuteImpl(ctx context.Context, deviceCode string) (entities.Device, error)
}

type AssignDeviceToVehicleRepository interface {
	ExecuteImpl(ctx context.Context, vehicleID, deviceID, reason string, assignedAt time.Time) (entities.VehicleDeviceAssignment, error)
}

type GetVehicleDeviceHistoryRepository interface {
	ExecuteImpl(ctx context.Context, vehicleID string) ([]entities.VehicleDeviceAssignment, error)
}

type GetActiveAssignmentByDeviceRepository interface {
	ExecuteImpl(ctx context.Context, deviceID string) (entities.VehicleDeviceAssignment, error)
}

type UpdateDeviceStatusRepository interface {
	ExecuteImpl(ctx context.Context, deviceID string, status value_object.ConnectionStatus, lastSeen time.Time) error
}
