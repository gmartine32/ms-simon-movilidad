package telemetry

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
)

type InsertTelemetryIdempotentWithPostgresImpl struct {
	DB *sql.DB
}

// ExecuteImpl inserts a telemetry reading idempotently using ON CONFLICT (event_id) DO NOTHING.
// Returns inserted=false when event_id already exists.
func (r *InsertTelemetryIdempotentWithPostgresImpl) ExecuteImpl(ctx context.Context, reading entities.TelemetryReading) (bool, error) {
	const query = `
		INSERT INTO telemetry_events (
			event_id, device_id, vehicle_id, latitude, longitude, speed_kmh, fuel_level_liters, temperature_celsius, recorded_at
		)
		VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (event_id) DO NOTHING;
	`

	res, err := r.DB.ExecContext(ctx, query,
		reading.EventID,
		reading.DeviceID,
		reading.VehicleID,
		reading.Latitude,
		reading.Longitude,
		reading.SpeedKmh,
		reading.FuelLevelLiters,
		reading.TemperatureCelsius,
		reading.RecordedAt.UTC(),
	)
	if err != nil {
		return false, fmt.Errorf("insert telemetry event: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("telemetry rows affected: %w", err)
	}
	return affected > 0, nil
}
