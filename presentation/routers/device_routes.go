package routers

import (
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/container"
	deviceHandlers "giandev/ms/presentation/handlers/devices"
	"giandev/ms/presentation/middleware"
	deviceSchema "giandev/ms/presentation/schema/devices"

	"github.com/gin-gonic/gin"
)

func RegisterDeviceRoutes(v1 *gin.RouterGroup, c *container.IoTContainer) {
	authMW := middleware.AuthJWTMiddleware(c.TokenValidator)
	adminOrOp := middleware.RBACMiddleware(value_object.RoleAdmin, value_object.RoleOperator)
	allRoles := middleware.RBACMiddleware(value_object.RoleAdmin, value_object.RoleOperator, value_object.RoleViewer)

	devicesGroup := v1.Group("/devices", authMW)
	devicesGroup.POST("",
		adminOrOp,
		middleware.ValidateBody[deviceSchema.CreateDeviceBody](),
		deviceHandlers.NewCreateDeviceHandler(c.CreateDeviceService),
	)
	devicesGroup.GET("", allRoles, deviceHandlers.NewListDevicesHandler(c.ListDevicesService))
}
