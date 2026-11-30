package devices

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/value_object"
	"strings"
)

type CreateDeviceWithPostgresImpl struct {
	DB *sql.DB
}

func (r *CreateDeviceWithPostgresImpl) ExecuteImpl(ctx context.Context, device entities.Device) (entities.Device, error) {
	const query = `
		INSERT INTO devices (device_code, serial_number, firmware_version, connection_status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, device_code, serial_number, firmware_version, connection_status, last_seen_at, created_at, updated_at;
	`

	status := device.ConnectionStatus
	if status == "" {
		status = value_object.ConnectionStatusOffline
	}
	firmware := device.FirmwareVersion
	if firmware == "" {
		firmware = "1.0.0"
	}

	var created entities.Device
	var connStatus string
	var lastSeen sql.NullTime
	err := r.DB.QueryRowContext(ctx, query,
		device.DeviceCode,
		device.SerialNumber,
		firmware,
		string(status),
	).Scan(
		&created.ID, &created.DeviceCode, &created.SerialNumber, &created.FirmwareVersion,
		&connStatus, &lastSeen, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return entities.Device{}, domain_errors.ErrAlreadyExists
		}
		return entities.Device{}, fmt.Errorf("create device: %w", err)
	}

	created.ConnectionStatus = value_object.ConnectionStatus(connStatus)
	if lastSeen.Valid {
		t := lastSeen.Time.UTC()
		created.LastSeenAt = &t
	}
	created.CreatedAt = created.CreatedAt.UTC()
	created.UpdatedAt = created.UpdatedAt.UTC()
	return created, nil
}
