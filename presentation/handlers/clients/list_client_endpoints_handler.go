package clients

import (
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	ws "giandev/ms/presentation/websocket"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewListClientEndpointsHandler(service service_application.ListClientEndpointsService, hub *ws.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		endpoints, err := service.ExecuteService(c.Request.Context())
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		result := make([]dtos.ClientEndpointDto, len(endpoints))
		for i, ep := range endpoints {
			online := hub != nil && hub.IsClientConnected(ep.ClientID)
			result[i] = mappers.MapClientEndpointToDto(ep, online)
		}

		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "client endpoints retrieved",
			ServerTime: time.Now().UTC(),
			Data:       result,
		})
	}
}
