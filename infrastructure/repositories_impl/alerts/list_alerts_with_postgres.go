package alerts

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	"giandev/ms/infrastructure/mappers"
	"strings"
)

type ListAlertsWithPostgresImpl struct {
	DB *sql.DB
}

func (r *ListAlertsWithPostgresImpl) ExecuteImpl(ctx context.Context, statusFilter string) ([]entities.Alert, error) {
	const baseQuery = `
		SELECT a.id, a.vehicle_id, a.device_id, d.device_code, a.alert_type, a.severity, a.status,
		       a.message, a.autonomy_hours, a.fuel_level_liters, a.triggered_at, a.resolved_at
		FROM alerts a
		INNER JOIN devices d ON d.id = a.device_id
	`

	var (
		rows *sql.Rows
		err  error
	)
	filter := strings.ToUpper(strings.TrimSpace(statusFilter))
	if filter == "ACTIVE" || filter == "RESOLVED" {
		rows, err = r.DB.QueryContext(ctx, baseQuery+` WHERE a.status = $1 ORDER BY a.triggered_at DESC;`, filter)
	} else {
		rows, err = r.DB.QueryContext(ctx, baseQuery+` ORDER BY a.triggered_at DESC;`)
	}
	if err != nil {
		return nil, fmt.Errorf("list alerts: %w", err)
	}
	defer rows.Close()

	alerts := make([]entities.Alert, 0)
	for rows.Next() {
		var row mappers.AlertRow
		if err := rows.Scan(
			&row.ID, &row.VehicleID, &row.DeviceID, &row.DeviceCode,
			&row.AlertType, &row.Severity, &row.Status, &row.Message,
			&row.AutonomyHours, &row.FuelLevelLiters, &row.TriggeredAt, &row.ResolvedAt,
		); err != nil {
			return nil, fmt.Errorf("scan alert: %w", err)
		}
		alerts = append(alerts, mappers.MapAlertRowToEntity(row))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate alerts: %w", err)
	}
	return alerts, nil
}
