package websocket

import (
	"encoding/json"
	"giandev/ms/domain/events"
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"time"
)

// MarshalEventForRole serializes a domain event into JSON with role-based device code masking.
func MarshalEventForRole(event events.DomainEvent, role value_object.Role) ([]byte, error) {
	envelope := map[string]any{
		"type":        string(event.Type),
		"occurred_at": event.OccurredAt.UTC().Format(time.RFC3339),
		"server_time": time.Now().UTC().Format(time.RFC3339),
	}

	switch p := event.Payload.(type) {
	case events.TelemetryRecordedPayload:
		envelope["data"] = map[string]any{
			"event_id":                 p.EventID,
			"vehicle_id":               p.VehicleID,
			"device_id":                p.DeviceID,
			"device_code":              services.MaskDeviceCode(p.DeviceCode, role),
			"latitude":                 p.Latitude,
			"longitude":                p.Longitude,
			"speed_kmh":                p.SpeedKmh,
			"fuel_level_liters":        p.FuelLevelLiters,
			"fuel_percentage":          p.FuelPercentage,
			"temperature_celsius":      p.TemperatureCelsius,
			"estimated_autonomy_hours": p.EstimatedAutonomyHours,
			"health_status":            string(p.HealthStatus),
			"recorded_at":              p.RecordedAt.UTC().Format(time.RFC3339),
		}
	case events.AlertEventPayload:
		envelope["data"] = map[string]any{
			"alert_id":          p.AlertID,
			"vehicle_id":        p.VehicleID,
			"device_id":         p.DeviceID,
			"device_code":       services.MaskDeviceCode(p.DeviceCode, role),
			"alert_type":        string(p.AlertType),
			"severity":          string(p.Severity),
			"status":            string(p.Status),
			"message":           p.Message,
			"autonomy_hours":    p.AutonomyHours,
			"fuel_level_liters": p.FuelLevelLiters,
			"triggered_at":      p.TriggeredAt.UTC().Format(time.RFC3339),
			"resolved_at":       p.ResolvedAt,
		}
	case events.DeviceStatusPayload:
		envelope["data"] = map[string]any{
			"device_id":         p.DeviceID,
			"device_code":       services.MaskDeviceCode(p.DeviceCode, role),
			"vehicle_id":        p.VehicleID,
			"connection_status": string(p.ConnectionStatus),
			"last_seen_at":      p.LastSeenAt.UTC().Format(time.RFC3339),
		}
	case events.NotificationPayload:
		envelope["data"] = map[string]any{
			"title":       p.Title,
			"message":     p.Message,
			"severity":    string(p.Severity),
			"vehicle_id":  p.VehicleID,
			"device_code": services.MaskDeviceCode(p.DeviceCode, role),
			"created_at":  p.CreatedAt.UTC().Format(time.RFC3339),
		}
	default:
		envelope["data"] = event.Payload
	}

	return json.Marshal(envelope)
}
