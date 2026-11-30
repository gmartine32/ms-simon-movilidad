package vehicles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/infrastructure/mappers"
)

type GetVehicleWithStatePostgresImpl struct {
	DB *sql.DB
}

func (r *GetVehicleWithStatePostgresImpl) ExecuteImpl(ctx context.Context, vehicleID string) (entities.VehicleWithState, error) {
	const query = `
		SELECT
			v.id, v.plate, v.brand, v.model, v.year, v.tank_capacity_liters, v.avg_consumption_lph, v.status, v.created_at, v.updated_at,
			d.id, d.device_code, d.serial_number, d.firmware_version, d.connection_status, d.last_seen_at,
			s.last_event_id, s.latitude, s.longitude, s.speed_kmh, s.fuel_level_liters, s.fuel_percentage,
			s.temperature_celsius, s.estimated_autonomy_hours, s.health_status, s.recorded_at, s.updated_at
		FROM vehicles v
		LEFT JOIN vehicle_device_assignments a ON a.vehicle_id = v.id AND a.unassigned_at IS NULL
		LEFT JOIN devices d ON d.id = a.device_id
		LEFT JOIN vehicle_current_state s ON s.vehicle_id = v.id
		WHERE v.id = $1;
	`

	var row mappers.VehicleWithStateRow
	err := r.DB.QueryRowContext(ctx, query, vehicleID).Scan(
		&row.VehicleID, &row.Plate, &row.Brand, &row.Model, &row.Year,
		&row.TankCapacityLiters, &row.AvgConsumptionLPH, &row.Status, &row.CreatedAt, &row.UpdatedAt,
		&row.DeviceID, &row.DeviceCode, &row.SerialNumber, &row.FirmwareVersion, &row.ConnectionStatus, &row.LastSeenAt,
		&row.StateEventID, &row.Latitude, &row.Longitude, &row.SpeedKmh, &row.FuelLevelLiters, &row.FuelPercentage,
		&row.TemperatureCelsius, &row.EstimatedAutonomyHours, &row.HealthStatus, &row.RecordedAt, &row.StateUpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.VehicleWithState{}, domain_errors.ErrNotFound
		}
		return entities.VehicleWithState{}, fmt.Errorf("get vehicle with state: %w", err)
	}

	return mappers.MapVehicleWithStateRowToEntity(row), nil
}
