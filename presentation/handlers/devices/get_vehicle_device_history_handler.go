package devices

import (
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	"giandev/ms/presentation/middleware"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewGetVehicleDeviceHistoryHandler(service service_application.GetVehicleDeviceHistoryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, _ := middleware.GetAuthClaims(c)
		vehicleID := c.Param("id")

		history, err := service.ExecuteService(c.Request.Context(), vehicleID)
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		result := make([]dtos.VehicleDeviceAssignmentDto, len(history))
		for i, item := range history {
			result[i] = mappers.MapAssignmentToDto(item, claims.Role)
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "vehicle device history retrieved",
			ServerTime: time.Now().UTC(),
			Data:       result,
		})
	}
}
