package notifications

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/events"
	"giandev/ms/domain/ports/application/use_case"
	"giandev/ms/domain/value_object"
	"strings"
	"time"
)

type SendTargetedNotificationServiceImpl struct {
	PublishEventUseCase use_case.PublishEventUseCase
}

func (s *SendTargetedNotificationServiceImpl) ExecuteService(_ context.Context, notification entities.TargetedNotification) error {
	notification.Title = strings.TrimSpace(notification.Title)
	notification.Message = strings.TrimSpace(notification.Message)
	if notification.Title == "" || notification.Message == "" {
		return domain_errors.ErrInvalidInput
	}
	for _, ct := range notification.TargetClientTypes {
		if !ct.IsValid() {
			return domain_errors.ErrInvalidInput
		}
	}
	if notification.Severity == "" {
		notification.Severity = value_object.AlertSeverityWarning
	}

	now := time.Now().UTC()
	if s.PublishEventUseCase != nil {
		s.PublishEventUseCase.ExecuteUseCase(events.DomainEvent{
			Type:       events.EventTypeNotificationDispatch,
			OccurredAt: now,
			Target: events.EventTarget{
				VehicleID:   notification.VehicleID,
				ClientIDs:   notification.TargetClientIDs,
				UserIDs:     notification.TargetUserIDs,
				ClientTypes: notification.TargetClientTypes,
			},
			Payload: events.NotificationPayload{
				Title:      notification.Title,
				Message:    notification.Message,
				Severity:   notification.Severity,
				VehicleID:  notification.VehicleID,
				DeviceCode: notification.DeviceCode,
				CreatedAt:  now,
			},
		})
	}
	return nil
}
