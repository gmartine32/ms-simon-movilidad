package routers

import (
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/container"
	alertHandlers "giandev/ms/presentation/handlers/alerts"
	"giandev/ms/presentation/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterAlertRoutes(v1 *gin.RouterGroup, c *container.IoTContainer) {
	authMW := middleware.AuthJWTMiddleware(c.TokenValidator)
	adminOnly := middleware.RBACMiddleware(value_object.RoleAdmin)

	// Predictive alerts are strictly restricted to ADMIN role
	alertsGroup := v1.Group("/alerts", authMW, adminOnly)
	alertsGroup.GET("", alertHandlers.NewListAlertsHandler(c.ListAlertsService))
	alertsGroup.PATCH("/:id/resolve", alertHandlers.NewResolveAlertHandler(c.ResolveAlertService))
}
