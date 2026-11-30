package mappers

import (
	"database/sql"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
	"time"
)

type VehicleWithStateRow struct {
	VehicleID              string
	Plate                  string
	Brand                  string
	Model                  string
	Year                   int
	TankCapacityLiters     float64
	AvgConsumptionLPH      float64
	Status                 string
	CreatedAt              time.Time
	UpdatedAt              time.Time
	DeviceID               sql.NullString
	DeviceCode             sql.NullString
	SerialNumber           sql.NullString
	FirmwareVersion        sql.NullString
	ConnectionStatus       sql.NullString
	LastSeenAt             sql.NullTime
	StateEventID           sql.NullString
	Latitude               sql.NullFloat64
	Longitude              sql.NullFloat64
	SpeedKmh               sql.NullFloat64
	FuelLevelLiters        sql.NullFloat64
	FuelPercentage         sql.NullFloat64
	TemperatureCelsius     sql.NullFloat64
	EstimatedAutonomyHours sql.NullFloat64
	HealthStatus           sql.NullString
	RecordedAt             sql.NullTime
	StateUpdatedAt         sql.NullTime
}

func MapVehicleWithStateRowToEntity(row VehicleWithStateRow) entities.VehicleWithState {
	result := entities.VehicleWithState{
		Vehicle: entities.Vehicle{
			ID:                 row.VehicleID,
			Plate:              row.Plate,
			Brand:              row.Brand,
			Model:              row.Model,
			Year:               row.Year,
			TankCapacityLiters: row.TankCapacityLiters,
			AvgConsumptionLPH:  row.AvgConsumptionLPH,
			Status:             row.Status,
			CreatedAt:          row.CreatedAt.UTC(),
			UpdatedAt:          row.UpdatedAt.UTC(),
		},
	}

	if row.DeviceID.Valid {
		var lastSeen *time.Time
		if row.LastSeenAt.Valid {
			t := row.LastSeenAt.Time.UTC()
			lastSeen = &t
		}
		result.ActiveDevice = &entities.Device{
			ID:               row.DeviceID.String,
			DeviceCode:       row.DeviceCode.String,
			SerialNumber:     row.SerialNumber.String,
			FirmwareVersion:  row.FirmwareVersion.String,
			ConnectionStatus: value_object.ConnectionStatus(row.ConnectionStatus.String),
			LastSeenAt:       lastSeen,
		}
	}

	if row.StateEventID.Valid {
		var autonomy *float64
		if row.EstimatedAutonomyHours.Valid {
			val := row.EstimatedAutonomyHours.Float64
			autonomy = &val
		}
		result.CurrentState = &entities.VehicleCurrentState{
			VehicleID:              row.VehicleID,
			DeviceID:               row.DeviceID.String,
			DeviceCode:             row.DeviceCode.String,
			LastEventID:            row.StateEventID.String,
			Latitude:               row.Latitude.Float64,
			Longitude:              row.Longitude.Float64,
			SpeedKmh:               row.SpeedKmh.Float64,
			FuelLevelLiters:        row.FuelLevelLiters.Float64,
			FuelPercentage:         row.FuelPercentage.Float64,
			TemperatureCelsius:     row.TemperatureCelsius.Float64,
			EstimatedAutonomyHours: autonomy,
			HealthStatus:           value_object.HealthStatus(row.HealthStatus.String),
			RecordedAt:             row.RecordedAt.Time.UTC(),
			UpdatedAt:              row.StateUpdatedAt.Time.UTC(),
		}
	}

	return result
}
