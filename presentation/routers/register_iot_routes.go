package routers

import (
	"giandev/ms/presentation/container"

	"github.com/gin-gonic/gin"
)

func RegisterIoTRoutes(v1 *gin.RouterGroup, c *container.IoTContainer) {
	RegisterAuthRoutes(v1, c)
	RegisterVehicleRoutes(v1, c)
	RegisterDeviceRoutes(v1, c)
	RegisterTelemetryRoutes(v1, c)
	RegisterAlertRoutes(v1, c)
	RegisterClientRoutes(v1, c)
	RegisterNotificationRoutes(v1, c)
	RegisterWebSocketRoutes(v1, c)
}
