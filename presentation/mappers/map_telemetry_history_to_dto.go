package mappers

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
)

func MapTelemetryHistoryToDto(h entities.TelemetryHistory, role value_object.Role) dtos.TelemetryHistoryDto {
	points := make([]dtos.TelemetryHistoryPointDto, len(h.Points))
	for i, p := range h.Points {
		points[i] = dtos.TelemetryHistoryPointDto{
			RecordedAt:         p.RecordedAt,
			Latitude:           p.Latitude,
			Longitude:          p.Longitude,
			SpeedKmh:           p.SpeedKmh,
			FuelLevelLiters:    p.FuelLevelLiters,
			FuelPercentage:     p.FuelPercentage,
			TemperatureCelsius: p.TemperatureCelsius,
		}
	}

	return dtos.TelemetryHistoryDto{
		VehicleID:                   h.VehicleID,
		DeviceCode:                  services.MaskDeviceCode(h.DeviceCode, role),
		TankCapacityLiters:          h.TankCapacityLiters,
		AvgConsumptionLPH:           h.AvgConsumptionLPH,
		CriticalFuelThresholdLiters: h.CriticalFuelThresholdLiters,
		From:                        h.From,
		To:                          h.To,
		Points:                      points,
	}
}
