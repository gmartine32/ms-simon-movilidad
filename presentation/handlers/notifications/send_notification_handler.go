package notifications

import (
	"giandev/ms/domain/entities"
	"giandev/ms/domain/ports/application/service_application"
	"giandev/ms/domain/value_object"
	"giandev/ms/presentation/dtos"
	"giandev/ms/presentation/mappers"
	schema "giandev/ms/presentation/schema/notifications"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func NewSendNotificationHandler(service service_application.SendTargetedNotificationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, ok := c.MustGet("body").(*schema.SendNotificationBody)
		if !ok {
			c.JSON(http.StatusBadRequest, dtos.APIResponse{Status: http.StatusBadRequest, Success: false, Message: "invalid body", ServerTime: time.Now().UTC()})
			return
		}

		clientTypes := make([]value_object.ClientType, 0, len(body.TargetClientTypes))
		for _, ct := range body.TargetClientTypes {
			clientTypes = append(clientTypes, value_object.ClientType(ct))
		}

		err := service.ExecuteService(c.Request.Context(), entities.TargetedNotification{
			Title:             body.Title,
			Message:           body.Message,
			Severity:          value_object.AlertSeverity(body.Severity),
			VehicleID:         body.VehicleID,
			DeviceCode:        body.DeviceCode,
			TargetClientIDs:   body.TargetClientIDs,
			TargetUserIDs:     body.TargetUserIDs,
			TargetClientTypes: clientTypes,
		})
		if err != nil {
			code, msg := mappers.MapDomainErrorToHTTP(err)
			c.JSON(code, dtos.APIResponse{Status: code, Success: false, Message: msg, ServerTime: time.Now().UTC()})
			return
		}

		c.JSON(http.StatusAccepted, dtos.APIResponse{
			Status:     http.StatusAccepted,
			Success:    true,
			Message:    "notification dispatched",
			ServerTime: time.Now().UTC(),
		})
	}
}
