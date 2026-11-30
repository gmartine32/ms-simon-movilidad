package routers

import (
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/container"
	clientHandlers "giandev/ms/presentation/handlers/clients"
	"giandev/ms/presentation/middleware"
	clientSchema "giandev/ms/presentation/schema/clients"

	"github.com/gin-gonic/gin"
)

func RegisterClientRoutes(v1 *gin.RouterGroup, c *container.IoTContainer) {
	authMW := middleware.AuthJWTMiddleware(c.TokenValidator)
	adminOrOp := middleware.RBACMiddleware(value_object.RoleAdmin, value_object.RoleOperator)
	allRoles := middleware.RBACMiddleware(value_object.RoleAdmin, value_object.RoleOperator, value_object.RoleViewer)

	clientsGroup := v1.Group("/clients", authMW)
	clientsGroup.POST("/register",
		allRoles,
		middleware.ValidateBody[clientSchema.RegisterClientEndpointBody](),
		clientHandlers.NewRegisterClientEndpointHandler(c.RegisterClientEndpointService, c.Hub),
	)
	clientsGroup.GET("", adminOrOp, clientHandlers.NewListClientEndpointsHandler(c.ListClientEndpointsService, c.Hub))
}
