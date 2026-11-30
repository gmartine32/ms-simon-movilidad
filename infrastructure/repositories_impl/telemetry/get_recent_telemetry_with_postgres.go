package telemetry

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
)

type GetRecentTelemetryWithPostgresImpl struct {
	DB *sql.DB
}

func (r *GetRecentTelemetryWithPostgresImpl) ExecuteImpl(ctx context.Context, vehicleID string, limit int) ([]entities.TelemetryReading, error) {
	if limit <= 0 {
		limit = 20
	}
	const query = `
		SELECT id, event_id, device_id, vehicle_id, latitude, longitude, speed_kmh, fuel_level_liters, temperature_celsius, recorded_at, ingested_at
		FROM telemetry_events
		WHERE vehicle_id = $1
		ORDER BY recorded_at DESC
		LIMIT $2;
	`

	rows, err := r.DB.QueryContext(ctx, query, vehicleID, limit)
	if err != nil {
		return nil, fmt.Errorf("get recent telemetry: %w", err)
	}
	defer rows.Close()

	readings := make([]entities.TelemetryReading, 0)
	for rows.Next() {
		var item entities.TelemetryReading
		if err := rows.Scan(
			&item.ID, &item.EventID, &item.DeviceID, &item.VehicleID,
			&item.Latitude, &item.Longitude, &item.SpeedKmh, &item.FuelLevelLiters,
			&item.TemperatureCelsius, &item.RecordedAt, &item.IngestedAt,
		); err != nil {
			return nil, fmt.Errorf("scan recent telemetry: %w", err)
		}
		item.RecordedAt = item.RecordedAt.UTC()
		item.IngestedAt = item.IngestedAt.UTC()
		readings = append(readings, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recent telemetry: %w", err)
	}
	return readings, nil
}
