package middleware

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// RBACMiddleware enforces role-based access control for ADMIN, OPERATOR, and VIEWER roles.
func RBACMiddleware(allowedRoles ...value_object.Role) gin.HandlerFunc {
	allowed := make(map[value_object.Role]struct{}, len(allowedRoles))
	for _, r := range allowedRoles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		raw, exists := c.Get(AuthClaimsContextKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, dtos.APIResponse{
				Status:     http.StatusUnauthorized,
				Success:    false,
				Message:    "unauthorized",
				ServerTime: time.Now().UTC(),
			})
			c.Abort()
			return
		}

		claims, ok := raw.(entities.AuthClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, dtos.APIResponse{
				Status:     http.StatusUnauthorized,
				Success:    false,
				Message:    "invalid auth claims",
				ServerTime: time.Now().UTC(),
			})
			c.Abort()
			return
		}

		if _, permitted := allowed[claims.Role]; !permitted {
			c.JSON(http.StatusForbidden, dtos.APIResponse{
				Status:     http.StatusForbidden,
				Success:    false,
				Message:    "access denied for role",
				ServerTime: time.Now().UTC(),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
