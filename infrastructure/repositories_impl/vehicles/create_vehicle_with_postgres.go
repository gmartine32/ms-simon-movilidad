package vehicles

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"strings"
)

type CreateVehicleWithPostgresImpl struct {
	DB *sql.DB
}

func (r *CreateVehicleWithPostgresImpl) ExecuteImpl(ctx context.Context, vehicle entities.Vehicle) (entities.Vehicle, error) {
	const query = `
		INSERT INTO vehicles (plate, brand, model, year, tank_capacity_liters, avg_consumption_lph, status)
		VALUES (UPPER($1), $2, $3, $4, $5, $6, $7)
		RETURNING id, plate, brand, model, year, tank_capacity_liters, avg_consumption_lph, status, created_at, updated_at;
	`

	status := vehicle.Status
	if status == "" {
		status = "ACTIVE"
	}

	var created entities.Vehicle
	err := r.DB.QueryRowContext(ctx, query,
		vehicle.Plate,
		vehicle.Brand,
		vehicle.Model,
		vehicle.Year,
		vehicle.TankCapacityLiters,
		vehicle.AvgConsumptionLPH,
		status,
	).Scan(
		&created.ID,
		&created.Plate,
		&created.Brand,
		&created.Model,
		&created.Year,
		&created.TankCapacityLiters,
		&created.AvgConsumptionLPH,
		&created.Status,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return entities.Vehicle{}, domain_errors.ErrAlreadyExists
		}
		return entities.Vehicle{}, fmt.Errorf("create vehicle: %w", err)
	}

	created.CreatedAt = created.CreatedAt.UTC()
	created.UpdatedAt = created.UpdatedAt.UTC()
	return created, nil
}
