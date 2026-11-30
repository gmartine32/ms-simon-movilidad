package alerts

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/infrastructure/mappers"
	"strings"
)

type CreateAlertWithPostgresImpl struct {
	DB *sql.DB
}

func (r *CreateAlertWithPostgresImpl) ExecuteImpl(ctx context.Context, alert entities.Alert) (entities.Alert, error) {
	const query = `
		INSERT INTO alerts (vehicle_id, device_id, alert_type, severity, status, message, autonomy_hours, fuel_level_liters, triggered_at)
		VALUES ($1, $2, $3, $4, 'ACTIVE', $5, $6, $7, $8)
		RETURNING id, vehicle_id, device_id, alert_type, severity, status, message, autonomy_hours, fuel_level_liters, triggered_at, resolved_at;
	`

	var row mappers.AlertRow
	err := r.DB.QueryRowContext(ctx, query,
		alert.VehicleID,
		alert.DeviceID,
		string(alert.AlertType),
		string(alert.Severity),
		alert.Message,
		alert.AutonomyHours,
		alert.FuelLevelLiters,
		alert.TriggeredAt.UTC(),
	).Scan(
		&row.ID, &row.VehicleID, &row.DeviceID, &row.AlertType,
		&row.Severity, &row.Status, &row.Message, &row.AutonomyHours,
		&row.FuelLevelLiters, &row.TriggeredAt, &row.ResolvedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return entities.Alert{}, domain_errors.ErrAlertAlreadyActive
		}
		return entities.Alert{}, fmt.Errorf("create alert: %w", err)
	}

	row.DeviceCode = alert.DeviceCode
	return mappers.MapAlertRowToEntity(row), nil
}
