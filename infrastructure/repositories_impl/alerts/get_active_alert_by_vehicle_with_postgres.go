package alerts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
	"giandev/ms/infrastructure/mappers"
)

type GetActiveAlertByVehicleWithPostgresImpl struct {
	DB *sql.DB
}

func (r *GetActiveAlertByVehicleWithPostgresImpl) ExecuteImpl(ctx context.Context, vehicleID string, alertType value_object.AlertType) (*entities.Alert, error) {
	const query = `
		SELECT a.id, a.vehicle_id, a.device_id, d.device_code, a.alert_type, a.severity, a.status,
		       a.message, a.autonomy_hours, a.fuel_level_liters, a.triggered_at, a.resolved_at
		FROM alerts a
		INNER JOIN devices d ON d.id = a.device_id
		WHERE a.vehicle_id = $1 AND a.alert_type = $2 AND a.status = 'ACTIVE'
		LIMIT 1;
	`

	var row mappers.AlertRow
	err := r.DB.QueryRowContext(ctx, query, vehicleID, string(alertType)).Scan(
		&row.ID, &row.VehicleID, &row.DeviceID, &row.DeviceCode,
		&row.AlertType, &row.Severity, &row.Status, &row.Message,
		&row.AutonomyHours, &row.FuelLevelLiters, &row.TriggeredAt, &row.ResolvedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get active alert by vehicle: %w", err)
	}

	alert := mappers.MapAlertRowToEntity(row)
	return &alert, nil
}
