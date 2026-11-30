package routers

import (
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/container"
	notificationHandlers "giandev/ms/presentation/handlers/notifications"
	"giandev/ms/presentation/middleware"
	notificationSchema "giandev/ms/presentation/schema/notifications"

	"github.com/gin-gonic/gin"
)

func RegisterNotificationRoutes(v1 *gin.RouterGroup, c *container.IoTContainer) {
	authMW := middleware.AuthJWTMiddleware(c.TokenValidator)
	adminOrOp := middleware.RBACMiddleware(value_object.RoleAdmin, value_object.RoleOperator)

	notificationsGroup := v1.Group("/notifications", authMW)
	notificationsGroup.POST("/send",
		adminOrOp,
		middleware.ValidateBody[notificationSchema.SendNotificationBody](),
		notificationHandlers.NewSendNotificationHandler(c.SendTargetedNotificationSvc),
	)
}
