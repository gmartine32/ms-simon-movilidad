package middleware

import (
	"giandev/ms/domain/ports/infrastructure"
	"giandev/ms/presentation/dtos"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const AuthClaimsContextKey = "auth_claims"

// AuthJWTMiddleware validates Bearer JWT tokens using the manual HMAC-SHA256 TokenValidator.
func AuthJWTMiddleware(validator infrastructure.TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		token := ""
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		}
		if token == "" {
			c.JSON(http.StatusUnauthorized, dtos.APIResponse{
				Status:     http.StatusUnauthorized,
				Success:    false,
				Message:    "missing or invalid authorization header",
				ServerTime: time.Now().UTC(),
			})
			c.Abort()
			return
		}

		claims, err := validator.ExecuteImpl(token, time.Now().UTC())
		if err != nil {
			c.JSON(http.StatusUnauthorized, dtos.APIResponse{
				Status:     http.StatusUnauthorized,
				Success:    false,
				Message:    err.Error(),
				ServerTime: time.Now().UTC(),
			})
			c.Abort()
			return
		}

		c.Set(AuthClaimsContextKey, claims)
		c.Next()
	}
}
