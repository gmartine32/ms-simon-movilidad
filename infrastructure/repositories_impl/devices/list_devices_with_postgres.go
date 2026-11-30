package devices

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
)

type ListDevicesWithPostgresImpl struct {
	DB *sql.DB
}

func (r *ListDevicesWithPostgresImpl) ExecuteImpl(ctx context.Context) ([]entities.Device, error) {
	const query = `
		SELECT id, device_code, serial_number, firmware_version, connection_status, last_seen_at, created_at, updated_at
		FROM devices
		ORDER BY created_at DESC;
	`

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	devices := make([]entities.Device, 0)
	for rows.Next() {
		var d entities.Device
		var connStatus string
		var lastSeen sql.NullTime
		if err := rows.Scan(
			&d.ID, &d.DeviceCode, &d.SerialNumber, &d.FirmwareVersion,
			&connStatus, &lastSeen, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		d.ConnectionStatus = value_object.ConnectionStatus(connStatus)
		if lastSeen.Valid {
			t := lastSeen.Time.UTC()
			d.LastSeenAt = &t
		}
		d.CreatedAt = d.CreatedAt.UTC()
		d.UpdatedAt = d.UpdatedAt.UTC()
		devices = append(devices, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate devices: %w", err)
	}
	return devices, nil
}
