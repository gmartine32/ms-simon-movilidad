package clients

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	"giandev/ms/presentation/middleware"
	schema "giandev/ms/presentation/schema/clients"
	ws "giandev/ms/presentation/websocket"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewRegisterClientEndpointHandler(service service_application.RegisterClientEndpointService, hub *ws.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := c.MustGet("body").(*schema.RegisterClientEndpointBody)
		if !ok {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: "invalid body", ServerTime: time.Now().UTC()})
			return
		}
		claims, _ := middleware.GetAuthClaims(c)

		saved, err := service.ExecuteService(c.Request.Context(), entities.ClientEndpoint{
			ClientID:    body.ClientID,
			UserID:      claims.Subject,
			ClientType:  value_object.ClientType(body.ClientType),
			DeviceLabel: body.DeviceLabel,
			VehicleIDs:  body.VehicleIDs,
			DeviceIDs:   body.DeviceIDs,
		})
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		online := hub != nil && hub.IsClientConnected(saved.ClientID)
		c.JSON(http.StatusOK, dtos.APIResponse{
			Status:     http.StatusOK,
			Success:    true,
			Message:    "client endpoint registered",
			ServerTime: time.Now().UTC(),
			Data:       mappers.MapClientEndpointToDto(saved, online),
		})
	}
}
