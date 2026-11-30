package middleware

import (
	"giandev/ms/domain/entities"

	"github.com/gin-gonic/gin"
)

func GetAuthClaims(c *gin.Context) (entities.AuthClaims, bool) {
	raw, exists := c.Get(AuthClaimsContextKey)
	if !exists {
		return entities.AuthClaims{}, false
	}
	claims, ok := raw.(entities.AuthClaims)
	return claims, ok
}
