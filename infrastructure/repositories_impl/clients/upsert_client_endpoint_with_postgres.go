package clients

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
)

type UpsertClientEndpointWithPostgresImpl struct {
	DB *sql.DB
}

func (r *UpsertClientEndpointWithPostgresImpl) ExecuteImpl(ctx context.Context, endpoint entities.ClientEndpoint) (entities.ClientEndpoint, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return entities.ClientEndpoint{}, fmt.Errorf("begin upsert client endpoint tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	const upsertQuery = `
		INSERT INTO client_endpoints (client_id, user_id, client_type, device_label, is_active, last_connected_at)
		VALUES ($1, $2, $3, $4, TRUE, $5)
		ON CONFLICT (client_id) DO UPDATE SET
			user_id = EXCLUDED.user_id,
			client_type = EXCLUDED.client_type,
			device_label = EXCLUDED.device_label,
			is_active = TRUE,
			last_connected_at = COALESCE(EXCLUDED.last_connected_at, client_endpoints.last_connected_at),
			updated_at = (NOW() AT TIME ZONE 'UTC')
		RETURNING id, client_id, user_id, client_type, device_label, is_active, last_connected_at, created_at, updated_at;
	`

	var saved entities.ClientEndpoint
	var cType string
	var lastConn sql.NullTime
	err = tx.QueryRowContext(ctx, upsertQuery,
		endpoint.ClientID,
		endpoint.UserID,
		string(endpoint.ClientType),
		endpoint.DeviceLabel,
		endpoint.LastConnectedAt,
	).Scan(
		&saved.ID, &saved.ClientID, &saved.UserID, &cType, &saved.DeviceLabel,
		&saved.IsActive, &lastConn, &saved.CreatedAt, &saved.UpdatedAt,
	)
	if err != nil {
		return entities.ClientEndpoint{}, fmt.Errorf("upsert client endpoint: %w", err)
	}

	if len(endpoint.VehicleIDs) > 0 || len(endpoint.DeviceIDs) > 0 {
		if _, err = tx.ExecContext(ctx, `DELETE FROM client_subscriptions WHERE client_id = $1`, saved.ClientID); err != nil {
			return entities.ClientEndpoint{}, fmt.Errorf("clear client subscriptions: %w", err)
		}
		for _, vID := range endpoint.VehicleIDs {
			if _, err = tx.ExecContext(ctx, `INSERT INTO client_subscriptions (client_id, vehicle_id) VALUES ($1, $2)`, saved.ClientID, vID); err != nil {
				return entities.ClientEndpoint{}, fmt.Errorf("insert vehicle subscription: %w", err)
			}
		}
		for _, dID := range endpoint.DeviceIDs {
			if _, err = tx.ExecContext(ctx, `INSERT INTO client_subscriptions (client_id, device_id) VALUES ($1, $2)`, saved.ClientID, dID); err != nil {
				return entities.ClientEndpoint{}, fmt.Errorf("insert device subscription: %w", err)
			}
		}
	}

	if err = tx.Commit(); err != nil {
		return entities.ClientEndpoint{}, fmt.Errorf("commit upsert client endpoint: %w", err)
	}

	saved.ClientType = value_object.ClientType(cType)
	if lastConn.Valid {
		t := lastConn.Time.UTC()
		saved.LastConnectedAt = &t
	}
	saved.VehicleIDs = endpoint.VehicleIDs
	saved.DeviceIDs = endpoint.DeviceIDs
	saved.CreatedAt = saved.CreatedAt.UTC()
	saved.UpdatedAt = saved.UpdatedAt.UTC()
	return saved, nil
}
