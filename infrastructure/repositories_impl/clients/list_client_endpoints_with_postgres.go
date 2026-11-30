package clients

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
)

type ListClientEndpointsWithPostgresImpl struct {
	DB *sql.DB
}

func (r *ListClientEndpointsWithPostgresImpl) ExecuteImpl(ctx context.Context) ([]entities.ClientEndpoint, error) {
	const query = `
		SELECT id, client_id, user_id, client_type, device_label, is_active, last_connected_at, created_at, updated_at
		FROM client_endpoints
		ORDER BY updated_at DESC;
	`

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list client endpoints: %w", err)
	}
	defer rows.Close()

	endpoints := make([]entities.ClientEndpoint, 0)
	for rows.Next() {
		var item entities.ClientEndpoint
		var cType string
		var lastConn sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.ClientID, &item.UserID, &cType, &item.DeviceLabel,
			&item.IsActive, &lastConn, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan client endpoint: %w", err)
		}
		item.ClientType = value_object.ClientType(cType)
		if lastConn.Valid {
			t := lastConn.Time.UTC()
			item.LastConnectedAt = &t
		}
		item.CreatedAt = item.CreatedAt.UTC()
		item.UpdatedAt = item.UpdatedAt.UTC()
		endpoints = append(endpoints, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate client endpoints: %w", err)
	}
	return endpoints, nil
}
