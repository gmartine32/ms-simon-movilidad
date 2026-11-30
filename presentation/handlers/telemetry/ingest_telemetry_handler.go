package telemetry

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/domain/services"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	"giandev/ms/presentation/middleware"
	schema "giandev/ms/presentation/schema/telemetry"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewIngestTelemetryHandler(service service_application.IngestTelemetryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := c.MustGet("body").(*schema.IngestTelemetryBody)
		if !ok {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: "invalid body", ServerTime: time.Now().UTC()})
			return
		}
		claims, _ := middleware.GetAuthClaims(c)

		recordedAt, err := time.Parse(time.RFC3339, body.RecordedAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: "invalid recorded_at RFC3339 timestamp", ServerTime: time.Now().UTC()})
			return
		}

		result, err := service.ExecuteService(c.Request.Context(), entities.TelemetryReading{
			EventID:            body.EventID,
			DeviceCode:         body.DeviceID,
			Latitude:           body.Latitude,
			Longitude:          body.Longitude,
			SpeedKmh:           body.SpeedKmh,
			FuelLevelLiters:    body.FuelLevel,
			TemperatureCelsius: body.Temperature,
			RecordedAt:         recordedAt.UTC(),
		})
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		statusCode := http.StatusAccepted
		msg := "telemetry ingested"
		if result.Duplicate {
			statusCode = http.StatusOK
			msg = "duplicate event ignored"
		}

		c.JSON(statusCode, dtos.APIResponse{
			Status:     statusCode,
			Success:    true,
			Message:    msg,
			ServerTime: time.Now().UTC(),
			Data: map[string]any{
				"event_id":                 result.EventID,
				"duplicate":                result.Duplicate,
				"vehicle_id":               result.VehicleID,
				"device_code":              services.MaskDeviceCode(result.DeviceCode, claims.Role),
				"estimated_autonomy_hours": result.EstimatedAutonomyHours,
				"fuel_percentage":          result.FuelPercentage,
				"health_status":            string(result.HealthStatus),
				"alert_triggered":          result.AlertTriggered,
				"alert_resolved":           result.AlertResolved,
			},
		})
	}
}
