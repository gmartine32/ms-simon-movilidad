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

func NewListDevicesHandler(service service_application.ListDevicesService) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, _ := middleware.GetAuthClaims(c)

		devices, err := service.ExecuteService(c.Request.Context())
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		result := make([]dtos.DeviceDto, len(devices))
		for i, d := range devices {
			result[i] = mappers.MapDeviceToDto(d, claims.Role)
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "devices retrieved",
			ServerTime: time.Now().UTC(),
			Data:       result,
		})
	}
}
