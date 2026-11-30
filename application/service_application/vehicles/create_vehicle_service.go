package vehicles

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/ports/application/use_case"
	"strings"
)

type CreateVehicleServiceImpl struct {
	CreateVehicleUseCase use_case.CreateVehicleUseCase
}

func (s *CreateVehicleServiceImpl) ExecuteService(ctx context.Context, vehicle entities.Vehicle) (entities.Vehicle, error) {
	vehicle.Plate = strings.TrimSpace(strings.ToUpper(vehicle.Plate))
	vehicle.Brand = strings.TrimSpace(vehicle.Brand)
	vehicle.Model = strings.TrimSpace(vehicle.Model)

	if vehicle.Plate == "" || vehicle.Brand == "" || vehicle.Model == "" ||
		vehicle.Year < 1950 || vehicle.Year > 2100 ||
		vehicle.TankCapacityLiters <= 0 || vehicle.AvgConsumptionLPH < 0 {
		return entities.Vehicle{}, domain_errors.ErrInvalidInput
	}

	return s.CreateVehicleUseCase.ExecuteUseCase(ctx, vehicle)
}
