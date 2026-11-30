package alerts

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/events"
	"giandev/ms/domain/ports/application/use_case"
	"strings"
	"time"
)

type ResolveAlertServiceImpl struct {
	ResolveAlertUseCase use_case.ResolveAlertUseCase
	PublishEventUseCase use_case.PublishEventUseCase
}

func (s *ResolveAlertServiceImpl) ExecuteService(ctx context.Context, alertID string) (entities.Alert, error) {
	if strings.TrimSpace(alertID) == "" {
		return entities.Alert{}, domain_errors.ErrInvalidInput
	}

	now := time.Now().UTC()
	resolved, err := s.ResolveAlertUseCase.ExecuteUseCase(ctx, strings.TrimSpace(alertID), now)
	if err != nil {
		return entities.Alert{}, err
	}

	if s.PublishEventUseCase != nil {
		s.PublishEventUseCase.ExecuteUseCase(events.DomainEvent{
			Type:       events.EventTypeAlertResolved,
			OccurredAt: now,
			Target:     events.EventTarget{AdminOnly: true, VehicleID: resolved.VehicleID, DeviceID: resolved.DeviceID},
			Payload: events.AlertEventPayload{
				AlertID:         resolved.ID,
				VehicleID:       resolved.VehicleID,
				DeviceID:        resolved.DeviceID,
				DeviceCode:      resolved.DeviceCode,
				AlertType:       resolved.AlertType,
				Severity:        resolved.Severity,
				Status:          resolved.Status,
				Message:         resolved.Message,
				AutonomyHours:   resolved.AutonomyHours,
				FuelLevelLiters: resolved.FuelLevelLiters,
				TriggeredAt:     resolved.TriggeredAt,
				ResolvedAt:      resolved.ResolvedAt,
			},
		})
	}

	return resolved, nil
}
