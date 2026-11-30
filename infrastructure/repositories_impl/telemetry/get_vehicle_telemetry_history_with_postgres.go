package telemetry

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	"time"
)

type GetVehicleTelemetryHistoryWithPostgresImpl struct {
	DB *sql.DB
}

func (r *GetVehicleTelemetryHistoryWithPostgresImpl) ExecuteImpl(ctx context.Context, vehicleID string, from, to time.Time, limit int) ([]entities.TelemetryHistoryPoint, error) {
	if limit <= 0 || limit > 5000 {
		limit = 1000
	}
	const query = `
		SELECT t.recorded_at, t.latitude, t.longitude, t.speed_kmh, t.fuel_level_liters,
		       CASE WHEN v.tank_capacity_liters > 0 THEN (t.fuel_level_liters / v.tank_capacity_liters) * 100.0 ELSE 0 END,
		       t.temperature_celsius
		FROM telemetry_events t
		INNER JOIN vehicles v ON v.id = t.vehicle_id
		WHERE t.vehicle_id = $1 AND t.recorded_at >= $2 AND t.recorded_at <= $3
		ORDER BY t.recorded_at ASC
		LIMIT $4;
	`

	rows, err := r.DB.QueryContext(ctx, query, vehicleID, from.UTC(), to.UTC(), limit)
	if err != nil {
		return nil, fmt.Errorf("get vehicle telemetry history: %w", err)
	}
	defer rows.Close()

	points := make([]entities.TelemetryHistoryPoint, 0)
	for rows.Next() {
		var p entities.TelemetryHistoryPoint
		if err := rows.Scan(
			&p.RecordedAt, &p.Latitude, &p.Longitude, &p.SpeedKmh,
			&p.FuelLevelLiters, &p.FuelPercentage, &p.TemperatureCelsius,
		); err != nil {
			return nil, fmt.Errorf("scan telemetry history point: %w", err)
		}
		p.RecordedAt = p.RecordedAt.UTC()
		points = append(points, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate telemetry history: %w", err)
	}
	return points, nil
}
