package devices

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	"giandev/ms/presentation/middleware"
	schema "giandev/ms/presentation/schema/devices"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewCreateDeviceHandler(service service_application.CreateDeviceService) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := c.MustGet("body").(*schema.CreateDeviceBody)
		if !ok {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: "invalid body", ServerTime: time.Now().UTC()})
			return
		}
		claims, _ := middleware.GetAuthClaims(c)

		device, err := service.ExecuteService(c.Request.Context(), entities.Device{
			DeviceCode:      body.DeviceCode,
			SerialNumber:    body.SerialNumber,
			FirmwareVersion: body.FirmwareVersion,
		})
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		c.JSON(http.StatusCreated, dtos.APIResponse{
			Status:     http.StatusCreated,
			Success:    true,
			Message:    "device created",
			ServerTime: time.Now().UTC(),
			Data:       mappers.MapDeviceToDto(device, claims.Role),
		})
	}
}
