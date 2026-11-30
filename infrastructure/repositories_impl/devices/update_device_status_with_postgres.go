package devices

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/value_object"
	"time"
)

type UpdateDeviceStatusWithPostgresImpl struct {
	DB *sql.DB
}

func (r *UpdateDeviceStatusWithPostgresImpl) ExecuteImpl(ctx context.Context, deviceID string, status value_object.ConnectionStatus, lastSeen time.Time) error {
	const query = `
		UPDATE devices
		SET connection_status = $1, last_seen_at = $2, updated_at = (NOW() AT TIME ZONE 'UTC')
		WHERE id = $3;
	`
	if _, err := r.DB.ExecContext(ctx, query, string(status), lastSeen.UTC(), deviceID); err != nil {
		return fmt.Errorf("update device status: %w", err)
	}
	return nil
}
