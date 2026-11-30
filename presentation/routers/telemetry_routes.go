package routers

import (
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/container"
	telemetryHandlers "giandev/ms/presentation/handlers/telemetry"
	"giandev/ms/presentation/middleware"
	telemetrySchema "giandev/ms/presentation/schema/telemetry"

	"github.com/gin-gonic/gin"
)

func RegisterTelemetryRoutes(v1 *gin.RouterGroup, c *container.IoTContainer) {
	authMW := middleware.AuthJWTMiddleware(c.TokenValidator)
	adminOrOp := middleware.RBACMiddleware(value_object.RoleAdmin, value_object.RoleOperator)

	telemetryGroup := v1.Group("/telemetry", authMW)
	telemetryGroup.POST("",
		adminOrOp,
		middleware.ValidateBody[telemetrySchema.IngestTelemetryBody](),
		telemetryHandlers.NewIngestTelemetryHandler(c.IngestTelemetryService),
	)
}
