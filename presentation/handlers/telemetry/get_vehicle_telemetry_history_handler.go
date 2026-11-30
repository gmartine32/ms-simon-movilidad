package telemetry

import (
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	"giandev/ms/presentation/middleware"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func NewGetVehicleTelemetryHistoryHandler(service service_application.GetVehicleTelemetryHistoryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, _ := middleware.GetAuthClaims(c)
		vehicleID := c.Param("id")

		now := time.Now().UTC()
		to := now
		from := now.Add(-24 * time.Hour)

		switch c.Query("range") {
		case "1h":
			from = now.Add(-1 * time.Hour)
		case "24h", "":
			from = now.Add(-24 * time.Hour)
		case "7d":
			from = now.Add(-7 * 24 * time.Hour)
		}

		if rawFrom := c.Query("from"); rawFrom != "" {
			if parsed, err := time.Parse(time.RFC3339, rawFrom); err == nil {
				from = parsed.UTC()
			}
		}
		if rawTo := c.Query("to"); rawTo != "" {
			if parsed, err := time.Parse(time.RFC3339, rawTo); err == nil {
				to = parsed.UTC()
			}
		}

		limit := 1000
		if rawLimit := c.Query("limit"); rawLimit != "" {
			if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
				limit = parsed
			}
		}

		history, err := service.ExecuteService(c.Request.Context(), vehicleID, from, to, limit)
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "telemetry history retrieved",
			ServerTime: time.Now().UTC(),
			Data:       mappers.MapTelemetryHistoryToDto(history, claims.Role),
		})
	}
}
