package telemetry

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
)

type UpsertVehicleCurrentStateWithPostgresImpl struct {
	DB *sql.DB
}

func (r *UpsertVehicleCurrentStateWithPostgresImpl) ExecuteImpl(ctx context.Context, state entities.VehicleCurrentState) error {
	const query = `
		INSERT INTO vehicle_current_state (
			vehicle_id, device_id, last_event_id, latitude, longitude, speed_kmh,
			fuel_level_liters, fuel_percentage, temperature_celsius,
			estimated_autonomy_hours, health_status, recorded_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, (NOW() AT TIME ZONE 'UTC'))
		ON CONFLICT (vehicle_id) DO UPDATE SET
			device_id = EXCLUDED.device_id,
			last_event_id = EXCLUDED.last_event_id,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			speed_kmh = EXCLUDED.speed_kmh,
			fuel_level_liters = EXCLUDED.fuel_level_liters,
			fuel_percentage = EXCLUDED.fuel_percentage,
			temperature_celsius = EXCLUDED.temperature_celsius,
			estimated_autonomy_hours = EXCLUDED.estimated_autonomy_hours,
			health_status = EXCLUDED.health_status,
			recorded_at = EXCLUDED.recorded_at,
			updated_at = (NOW() AT TIME ZONE 'UTC');
	`

	var autonomy sql.NullFloat64
	if state.EstimatedAutonomyHours != nil {
		autonomy = sql.NullFloat64{Float64: *state.EstimatedAutonomyHours, Valid: true}
	}

	if _, err := r.DB.ExecContext(ctx, query,
		state.VehicleID,
		state.DeviceID,
		state.LastEventID,
		state.Latitude,
		state.Longitude,
		state.SpeedKmh,
		state.FuelLevelLiters,
		state.FuelPercentage,
		state.TemperatureCelsius,
		autonomy,
		string(state.HealthStatus),
		state.RecordedAt.UTC(),
	); err != nil {
		return fmt.Errorf("upsert vehicle current state: %w", err)
	}
	return nil
}
