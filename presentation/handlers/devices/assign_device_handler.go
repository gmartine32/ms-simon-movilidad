package devices

import (
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	"giandev/ms/presentation/middleware"
	schema "giandev/ms/presentation/schema/devices"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewAssignDeviceHandler(service service_application.AssignDeviceService) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := c.MustGet("body").(*schema.AssignDeviceBody)
		if !ok {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: "invalid body", ServerTime: time.Now().UTC()})
			return
		}
		claims, _ := middleware.GetAuthClaims(c)
		vehicleID := c.Param("id")

		assignment, err := service.ExecuteService(c.Request.Context(), vehicleID, body.DeviceID, body.ReplacementReason)
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "device assigned to vehicle",
			ServerTime: time.Now().UTC(),
			Data:       mappers.MapAssignmentToDto(assignment, claims.Role),
		})
	}
}
