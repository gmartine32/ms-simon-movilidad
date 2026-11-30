package devices

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
)

type GetVehicleDeviceHistoryWithPostgresImpl struct {
	DB *sql.DB
}

func (r *GetVehicleDeviceHistoryWithPostgresImpl) ExecuteImpl(ctx context.Context, vehicleID string) ([]entities.VehicleDeviceAssignment, error) {
	const query = `
		SELECT a.id, a.vehicle_id, a.device_id, d.device_code, a.assigned_at, a.unassigned_at, a.replacement_reason
		FROM vehicle_device_assignments a
		INNER JOIN devices d ON d.id = a.device_id
		WHERE a.vehicle_id = $1
		ORDER BY a.assigned_at DESC;
	`

	rows, err := r.DB.QueryContext(ctx, query, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("get vehicle device history: %w", err)
	}
	defer rows.Close()

	history := make([]entities.VehicleDeviceAssignment, 0)
	for rows.Next() {
		var item entities.VehicleDeviceAssignment
		var unassignedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.VehicleID, &item.DeviceID, &item.DeviceCode,
			&item.AssignedAt, &unassignedAt, &item.ReplacementReason,
		); err != nil {
			return nil, fmt.Errorf("scan device history: %w", err)
		}
		item.AssignedAt = item.AssignedAt.UTC()
		if unassignedAt.Valid {
			t := unassignedAt.Time.UTC()
			item.UnassignedAt = &t
		}
		history = append(history, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate device history: %w", err)
	}
	return history, nil
}
