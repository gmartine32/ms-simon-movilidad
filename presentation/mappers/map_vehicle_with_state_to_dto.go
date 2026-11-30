package mappers

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
)

func MapVehicleWithStateToDto(v entities.VehicleWithState, role value_object.Role) dtos.VehicleDto {
	dto := dtos.VehicleDto{
		ID:                 v.Vehicle.ID,
		Plate:              v.Vehicle.Plate,
		Brand:              v.Vehicle.Brand,
		Model:              v.Vehicle.Model,
		Year:               v.Vehicle.Year,
		TankCapacityLiters: v.Vehicle.TankCapacityLiters,
		AvgConsumptionLPH:  v.Vehicle.AvgConsumptionLPH,
		Status:             v.Vehicle.Status,
	}

	if v.ActiveDevice != nil {
		devDto := MapDeviceToDto(*v.ActiveDevice, role)
		dto.ActiveDevice = &devDto
	}

	if v.CurrentState != nil {
		dto.CurrentState = &dtos.VehicleCurrentStateDto{
			DeviceCode:             services.MaskDeviceCode(v.CurrentState.DeviceCode, role),
			LastEventID:            v.CurrentState.LastEventID,
			Latitude:               v.CurrentState.Latitude,
			Longitude:              v.CurrentState.Longitude,
			SpeedKmh:               v.CurrentState.SpeedKmh,
			FuelLevelLiters:        v.CurrentState.FuelLevelLiters,
			FuelPercentage:         v.CurrentState.FuelPercentage,
			TemperatureCelsius:     v.CurrentState.TemperatureCelsius,
			EstimatedAutonomyHours: v.CurrentState.EstimatedAutonomyHours,
			HealthStatus:           string(v.CurrentState.HealthStatus),
			RecordedAt:             v.CurrentState.RecordedAt,
			UpdatedAt:              v.CurrentState.UpdatedAt,
		}
	}

	return dto
}
