package alerts

import (
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	"giandev/ms/presentation/middleware"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewResolveAlertHandler(service service_application.ResolveAlertService) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, _ := middleware.GetAuthClaims(c)
		alertID := c.Param("id")

		resolved, err := service.ExecuteService(c.Request.Context(), alertID)
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "alert resolved",
			ServerTime: time.Now().UTC(),
			Data:       mappers.MapAlertToDto(resolved, claims.Role),
		})
	}
}
