package devices

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/value_object"
)

type GetDeviceByCodeWithPostgresImpl struct {
	DB *sql.DB
}

func (r *GetDeviceByCodeWithPostgresImpl) ExecuteImpl(ctx context.Context, deviceCode string) (entities.Device, error) {
	const query = `
		SELECT id, device_code, serial_number, firmware_version, connection_status, last_seen_at, created_at, updated_at
		FROM devices
		WHERE device_code = $1 OR id::text = $1;
	`

	var d entities.Device
	var connStatus string
	var lastSeen sql.NullTime
	err := r.DB.QueryRowContext(ctx, query, deviceCode).Scan(
		&d.ID, &d.DeviceCode, &d.SerialNumber, &d.FirmwareVersion,
		&connStatus, &lastSeen, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Device{}, domain_errors.ErrNotFound
		}
		return entities.Device{}, fmt.Errorf("get device by code: %w", err)
	}

	d.ConnectionStatus = value_object.ConnectionStatus(connStatus)
	if lastSeen.Valid {
		t := lastSeen.Time.UTC()
		d.LastSeenAt = &t
	}
	d.CreatedAt = d.CreatedAt.UTC()
	d.UpdatedAt = d.UpdatedAt.UTC()
	return d, nil
}
