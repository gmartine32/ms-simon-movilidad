package routers

import (
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/container"
	authHandlers "giandev/ms/presentation/handlers/auth"
	"giandev/ms/presentation/middleware"
	authSchema "giandev/ms/presentation/schema/auth"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(v1 *gin.RouterGroup, c *container.IoTContainer) {
	authMW := middleware.AuthJWTMiddleware(c.TokenValidator)
	adminOnly := middleware.RBACMiddleware(value_object.RoleAdmin)

	authGroup := v1.Group("/auth")
	authGroup.POST("/login",
		middleware.ValidateBody[authSchema.LoginBody](),
		authHandlers.NewLoginHandler(c.LoginService),
	)
	authGroup.POST("/register",
		authMW,
		adminOnly,
		middleware.ValidateBody[authSchema.RegisterUserBody](),
		authHandlers.NewRegisterUserHandler(c.RegisterUserService),
	)
}
