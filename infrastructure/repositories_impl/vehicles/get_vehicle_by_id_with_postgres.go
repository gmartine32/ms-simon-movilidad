package vehicles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
)

type GetVehicleByIDWithPostgresImpl struct {
	DB *sql.DB
}

func (r *GetVehicleByIDWithPostgresImpl) ExecuteImpl(ctx context.Context, vehicleID string) (entities.Vehicle, error) {
	const query = `
		SELECT id, plate, brand, model, year, tank_capacity_liters, avg_consumption_lph, status, created_at, updated_at
		FROM vehicles
		WHERE id = $1;
	`

	var v entities.Vehicle
	err := r.DB.QueryRowContext(ctx, query, vehicleID).Scan(
		&v.ID, &v.Plate, &v.Brand, &v.Model, &v.Year,
		&v.TankCapacityLiters, &v.AvgConsumptionLPH, &v.Status, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Vehicle{}, domain_errors.ErrNotFound
		}
		return entities.Vehicle{}, fmt.Errorf("get vehicle by id: %w", err)
	}

	v.CreatedAt = v.CreatedAt.UTC()
	v.UpdatedAt = v.UpdatedAt.UTC()
	return v, nil
}
