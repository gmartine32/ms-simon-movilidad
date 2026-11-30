package vehicles

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	"giandev/ms/infrastructure/mappers"
)

type ListVehiclesWithStatePostgresImpl struct {
	DB *sql.DB
}

func (r *ListVehiclesWithStatePostgresImpl) ExecuteImpl(ctx context.Context) ([]entities.VehicleWithState, error) {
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
		ORDER BY v.created_at DESC;
	`

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list vehicles with state: %w", err)
	}
	defer rows.Close()

	vehicles := make([]entities.VehicleWithState, 0)
	for rows.Next() {
		var row mappers.VehicleWithStateRow
		if err := rows.Scan(
			&row.VehicleID, &row.Plate, &row.Brand, &row.Model, &row.Year,
			&row.TankCapacityLiters, &row.AvgConsumptionLPH, &row.Status, &row.CreatedAt, &row.UpdatedAt,
			&row.DeviceID, &row.DeviceCode, &row.SerialNumber, &row.FirmwareVersion, &row.ConnectionStatus, &row.LastSeenAt,
			&row.StateEventID, &row.Latitude, &row.Longitude, &row.SpeedKmh, &row.FuelLevelLiters, &row.FuelPercentage,
			&row.TemperatureCelsius, &row.EstimatedAutonomyHours, &row.HealthStatus, &row.RecordedAt, &row.StateUpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan vehicle with state: %w", err)
		}
		vehicles = append(vehicles, mappers.MapVehicleWithStateRowToEntity(row))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate vehicles with state: %w", err)
	}
	return vehicles, nil
}
