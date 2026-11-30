package routers

import (
	"giandev/ms/presentation/container"
	wsHandlers "giandev/ms/presentation/handlers/websocket"

	"github.com/gin-gonic/gin"
)

func RegisterWebSocketRoutes(v1 *gin.RouterGroup, c *container.IoTContainer) {
	// WebSocket endpoint validates JWT via query or Authorization header for Web/Mobile/Desktop/IoT
	v1.GET("/ws", wsHandlers.NewWebSocketHandler(c.TokenValidator, c.RegisterClientEndpointService, c.Hub))
}
