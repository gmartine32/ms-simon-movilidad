package telemetry

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
)

type IngestTelemetryBody struct {
	DeviceID    string  `json:"device_id"`
	EventID     string  `json:"event_id"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	SpeedKmh    float64 `json:"speed_kmh"`
	FuelLevel   float64 `json:"fuel_level"`
	Temperature float64 `json:"temperature"`
	RecordedAt  string  `json:"recorded_at"`
}

func (b IngestTelemetryBody) Validate() error {
	return validation.ValidateStruct(&b,
		validation.Field(&b.DeviceID, validation.Required),
		validation.Field(&b.EventID, validation.Required, validation.Length(1, 128)),
		validation.Field(&b.Latitude, validation.Min(-90.0), validation.Max(90.0)),
		validation.Field(&b.Longitude, validation.Min(-180.0), validation.Max(180.0)),
		validation.Field(&b.SpeedKmh, validation.Min(0.0)),
		validation.Field(&b.FuelLevel, validation.Min(0.0)),
		validation.Field(&b.RecordedAt, validation.Required, validation.Date(time.RFC3339)),
	)
}
