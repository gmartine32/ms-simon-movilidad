package alerts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/infrastructure/mappers"
	"time"
)

type ResolveAlertWithPostgresImpl struct {
	DB *sql.DB
}

func (r *ResolveAlertWithPostgresImpl) ExecuteImpl(ctx context.Context, alertID string, resolvedAt time.Time) (entities.Alert, error) {
	const query = `
		UPDATE alerts a
		SET status = 'RESOLVED', resolved_at = $2
		FROM devices d
		WHERE a.id = $1 AND d.id = a.device_id AND a.status = 'ACTIVE'
		RETURNING a.id, a.vehicle_id, a.device_id, d.device_code, a.alert_type, a.severity, a.status,
		          a.message, a.autonomy_hours, a.fuel_level_liters, a.triggered_at, a.resolved_at;
	`

	var row mappers.AlertRow
	err := r.DB.QueryRowContext(ctx, query, alertID, resolvedAt.UTC()).Scan(
		&row.ID, &row.VehicleID, &row.DeviceID, &row.DeviceCode,
		&row.AlertType, &row.Severity, &row.Status, &row.Message,
		&row.AutonomyHours, &row.FuelLevelLiters, &row.TriggeredAt, &row.ResolvedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Alert{}, domain_errors.ErrNotFound
		}
		return entities.Alert{}, fmt.Errorf("resolve alert: %w", err)
	}

	return mappers.MapAlertRowToEntity(row), nil
}
