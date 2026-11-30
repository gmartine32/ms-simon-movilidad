package websocket

import (
	"crypto/rand"
	"encoding/hex"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/domain/ports/infrastructure"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
	ws "giandev/ms/presentation/websocket"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// NewWebSocketHandler authenticates Web, Mobile, Desktop, and IoT clients via header or query token,
// registers client_id + client_type, and upgrades the connection to RFC 6455 WebSocket.
func NewWebSocketHandler(
	validator infrastructure.TokenValidator,
	registerClient service_application.RegisterClientEndpointService,
	hub *ws.Hub,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := strings.TrimSpace(c.Query("token"))
		if token == "" {
			authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
			if strings.HasPrefix(authHeader, "Bearer ") {
				token = strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			}
		}
		if token == "" {
			c.JSON(http.StatusUnauthorized, dtos.APIResponse{Status: http.StatusUnauthorized, Success: false, Message: "missing websocket token", ServerTime: time.Now().UTC()})
			return
		}

		claims, err := validator.ExecuteImpl(token, time.Now().UTC())
		if err != nil {
			c.JSON(http.StatusUnauthorized, dtos.APIResponse{Status: http.StatusUnauthorized, Success: false, Message: err.Error(), ServerTime: time.Now().UTC()})
			return
		}

		clientID := strings.TrimSpace(c.GetHeader("X-Client-ID"))
		if clientID == "" {
			clientID = strings.TrimSpace(c.Query("client_id"))
		}
		if clientID == "" {
			var buf [8]byte
			_, _ = rand.Read(buf[:])
			clientID = "ws-" + hex.EncodeToString(buf[:])
		}

		rawType := strings.ToUpper(strings.TrimSpace(c.GetHeader("X-Client-Type")))
		if rawType == "" {
			rawType = strings.ToUpper(strings.TrimSpace(c.Query("client_type")))
		}
		clientType := value_object.ClientType(rawType)
		if !clientType.IsValid() {
			clientType = value_object.ClientTypeWeb
		}

		conn, err := ws.UpgradeRFC6455(c.Writer, c.Request)
		if err != nil {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: err.Error(), ServerTime: time.Now().UTC()})
			return
		}

		now := time.Now().UTC()
		if registerClient != nil {
			_, _ = registerClient.ExecuteService(c.Request.Context(), entities.ClientEndpoint{
				ClientID:        clientID,
				UserID:          claims.Subject,
				ClientType:      clientType,
				DeviceLabel:     c.GetHeader("User-Agent"),
				LastConnectedAt: &now,
			})
		}

		client := &ws.Client{
			ClientID:   clientID,
			UserID:     claims.Subject,
			Role:       claims.Role,
			ClientType: clientType,
			Conn:       conn,
			Send:       make(chan []byte, 64),
		}

		if rawVehicles := strings.TrimSpace(c.Query("vehicle_ids")); rawVehicles != "" {
			client.SetSubscriptions(strings.Split(rawVehicles, ","), nil)
		}

		hub.Register(client)
		go client.WritePump(hub)
		go client.ReadPump(hub)
	}
}
