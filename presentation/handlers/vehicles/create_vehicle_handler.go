package vehicles

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	"giandev/ms/presentation/middleware"
	schema "giandev/ms/presentation/schema/vehicles"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewCreateVehicleHandler(service service_application.CreateVehicleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := c.MustGet("body").(*schema.CreateVehicleBody)
		if !ok {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: "invalid body", ServerTime: time.Now().UTC()})
			return
		}
		claims, _ := middleware.GetAuthClaims(c)

		created, err := service.ExecuteService(c.Request.Context(), entities.Vehicle{
			Plate:              body.Plate,
			Brand:              body.Brand,
			Model:              body.Model,
			Year:               body.Year,
			TankCapacityLiters: body.TankCapacityLiters,
			AvgConsumptionLPH:  body.AvgConsumptionLPH,
		})
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		c.JSON(http.StatusCreated, dtos.APIResponse{
			Status:     http.StatusCreated,
			Success:    true,
			Message:    "vehicle created",
			ServerTime: time.Now().UTC(),
			Data:       mappers.MapVehicleWithStateToDto(entities.VehicleWithState{Vehicle: created}, claims.Role),
		})
	}
}
