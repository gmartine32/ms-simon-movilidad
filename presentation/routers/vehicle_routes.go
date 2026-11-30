package routers

import (
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/container"
	deviceHandlers "giandev/ms/presentation/handlers/devices"
	telemetryHandlers "giandev/ms/presentation/handlers/telemetry"
	vehicleHandlers "giandev/ms/presentation/handlers/vehicles"
	"giandev/ms/presentation/middleware"
	deviceSchema "giandev/ms/presentation/schema/devices"
	vehicleSchema "giandev/ms/presentation/schema/vehicles"

	"github.com/gin-gonic/gin"
)

func RegisterVehicleRoutes(v1 *gin.RouterGroup, c *container.IoTContainer) {
	authMW := middleware.AuthJWTMiddleware(c.TokenValidator)
	adminOrOp := middleware.RBACMiddleware(value_object.RoleAdmin, value_object.RoleOperator)
	allRoles := middleware.RBACMiddleware(value_object.RoleAdmin, value_object.RoleOperator, value_object.RoleViewer)

	vehiclesGroup := v1.Group("/vehicles", authMW)
	vehiclesGroup.POST("",
		adminOrOp,
		middleware.ValidateBody[vehicleSchema.CreateVehicleBody](),
		vehicleHandlers.NewCreateVehicleHandler(c.CreateVehicleService),
	)
	vehiclesGroup.GET("", allRoles, vehicleHandlers.NewListVehiclesHandler(c.ListVehiclesService))
	vehiclesGroup.GET("/:id", allRoles, vehicleHandlers.NewGetVehicleHandler(c.GetVehicleService))
	vehiclesGroup.GET("/:id/telemetry/history", allRoles, telemetryHandlers.NewGetVehicleTelemetryHistoryHandler(c.GetVehicleTelemetryHistorySvc))
	vehiclesGroup.GET("/:id/devices/history", allRoles, deviceHandlers.NewGetVehicleDeviceHistoryHandler(c.GetVehicleDeviceHistoryService))
	vehiclesGroup.POST("/:id/device",
		adminOrOp,
		middleware.ValidateBody[deviceSchema.AssignDeviceBody](),
		deviceHandlers.NewAssignDeviceHandler(c.AssignDeviceService),
	)
}
