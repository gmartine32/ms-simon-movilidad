package devices

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
)

type GetActiveAssignmentByDeviceWithPostgresImpl struct {
	DB *sql.DB
}

func (r *GetActiveAssignmentByDeviceWithPostgresImpl) ExecuteImpl(ctx context.Context, deviceID string) (entities.VehicleDeviceAssignment, error) {
	const query = `
		SELECT a.id, a.vehicle_id, a.device_id, d.device_code, a.assigned_at, a.replacement_reason
		FROM vehicle_device_assignments a
		INNER JOIN devices d ON d.id = a.device_id
		WHERE a.device_id = $1 AND a.unassigned_at IS NULL;
	`

	var item entities.VehicleDeviceAssignment
	err := r.DB.QueryRowContext(ctx, query, deviceID).Scan(
		&item.ID, &item.VehicleID, &item.DeviceID, &item.DeviceCode, &item.AssignedAt, &item.ReplacementReason,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.VehicleDeviceAssignment{}, domain_errors.ErrDeviceNotAssigned
		}
		return entities.VehicleDeviceAssignment{}, fmt.Errorf("get active assignment by device: %w", err)
	}
	item.AssignedAt = item.AssignedAt.UTC()
	return item, nil
}
