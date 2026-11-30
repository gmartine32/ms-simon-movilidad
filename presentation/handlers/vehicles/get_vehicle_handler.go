package vehicles

import (
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	"giandev/ms/presentation/middleware"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewGetVehicleHandler(service service_application.GetVehicleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, _ := middleware.GetAuthClaims(c)
		vehicleID := c.Param("id")

		vehicle, err := service.ExecuteService(c.Request.Context(), vehicleID)
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "vehicle retrieved",
			ServerTime: time.Now().UTC(),
			Data:       mappers.MapVehicleWithStateToDto(vehicle, claims.Role),
		})
	}
}
