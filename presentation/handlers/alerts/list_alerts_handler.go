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

func NewListAlertsHandler(service service_application.ListAlertsService) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, _ := middleware.GetAuthClaims(c)
		statusFilter := c.Query("status")

		alerts, err := service.ExecuteService(c.Request.Context(), statusFilter)
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		result := make([]dtos.AlertDto, len(alerts))
		for i, a := range alerts {
			result[i] = mappers.MapAlertToDto(a, claims.Role)
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "alerts retrieved",
			ServerTime: time.Now().UTC(),
			Data:       result,
		})
	}
}
