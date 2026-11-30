package devices

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	"time"
)

type AssignDeviceToVehicleWithPostgresImpl struct {
	DB *sql.DB
}

// ExecuteImpl atomically closes any active assignment for the vehicle or device
// and creates the new active assignment while preserving full replacement history.
func (r *AssignDeviceToVehicleWithPostgresImpl) ExecuteImpl(ctx context.Context, vehicleID, deviceID, reason string, assignedAt time.Time) (entities.VehicleDeviceAssignment, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return entities.VehicleDeviceAssignment{}, fmt.Errorf("begin assign device tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	ts := assignedAt.UTC()
	if _, err = tx.ExecContext(ctx, `
		UPDATE vehicle_device_assignments
		SET unassigned_at = $1, replacement_reason = CASE WHEN replacement_reason = '' THEN $2 ELSE replacement_reason END
		WHERE (vehicle_id = $3 OR device_id = $4) AND unassigned_at IS NULL;
	`, ts, reason, vehicleID, deviceID); err != nil {
		return entities.VehicleDeviceAssignment{}, fmt.Errorf("close previous device assignment: %w", err)
	}

	var created entities.VehicleDeviceAssignment
	err = tx.QueryRowContext(ctx, `
		INSERT INTO vehicle_device_assignments (vehicle_id, device_id, assigned_at, replacement_reason)
		VALUES ($1, $2, $3, $4)
		RETURNING id, vehicle_id, device_id, assigned_at, replacement_reason;
	`, vehicleID, deviceID, ts, reason).Scan(
		&created.ID,
		&created.VehicleID,
		&created.DeviceID,
		&created.AssignedAt,
		&created.ReplacementReason,
	)
	if err != nil {
		return entities.VehicleDeviceAssignment{}, fmt.Errorf("insert device assignment: %w", err)
	}

	if err = tx.QueryRowContext(ctx, `SELECT device_code FROM devices WHERE id = $1`, deviceID).Scan(&created.DeviceCode); err != nil {
		return entities.VehicleDeviceAssignment{}, fmt.Errorf("fetch device code: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return entities.VehicleDeviceAssignment{}, fmt.Errorf("commit assign device tx: %w", err)
	}

	created.AssignedAt = created.AssignedAt.UTC()
	return created, nil
}
