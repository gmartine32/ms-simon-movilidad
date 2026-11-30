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

func NewListVehiclesHandler(service service_application.ListVehiclesService) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, _ := middleware.GetAuthClaims(c)

		vehicles, err := service.ExecuteService(c.Request.Context())
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		result := make([]dtos.VehicleDto, len(vehicles))
		for i, v := range vehicles {
			result[i] = mappers.MapVehicleWithStateToDto(v, claims.Role)
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "vehicles retrieved",
			ServerTime: time.Now().UTC(),
			Data:       result,
		})
	}
}
