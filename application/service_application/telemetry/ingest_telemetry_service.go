package telemetry

import (
	"context"
	"errors"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/events"
	"giandev/ms/domain/ports/application/use_case"
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"strings"
	"time"
)

type IngestTelemetryServiceImpl struct {
	GetDeviceByCodeUseCase           use_case.GetDeviceByCodeUseCase
	GetActiveAssignmentByDeviceUC    use_case.GetActiveAssignmentByDeviceUseCase
	GetVehicleByIDUseCase            use_case.GetVehicleByIDUseCase
	InsertTelemetryIdempotentUseCase use_case.InsertTelemetryIdempotentUseCase
	GetRecentTelemetryUseCase        use_case.GetRecentTelemetryUseCase
	UpsertVehicleCurrentStateUseCase use_case.UpsertVehicleCurrentStateUseCase
	UpdateDeviceStatusUseCase        use_case.UpdateDeviceStatusUseCase
	GetActiveAlertByVehicleUseCase   use_case.GetActiveAlertByVehicleUseCase
	CreateAlertUseCase               use_case.CreateAlertUseCase
	ResolveAlertUseCase              use_case.ResolveAlertUseCase
	PublishEventUseCase              use_case.PublishEventUseCase
	FuelAutonomyStrategy             services.FuelAutonomyStrategy
}

func (s *IngestTelemetryServiceImpl) ExecuteService(ctx context.Context, reading entities.TelemetryReading) (entities.TelemetryIngestResult, error) {
	reading.EventID = strings.TrimSpace(reading.EventID)
	deviceLookup := strings.TrimSpace(reading.DeviceCode)
	if deviceLookup == "" {
		deviceLookup = strings.TrimSpace(reading.DeviceID)
	}
	if reading.EventID == "" || deviceLookup == "" || reading.SpeedKmh < 0 || reading.FuelLevelLiters < 0 || reading.RecordedAt.IsZero() {
		return entities.TelemetryIngestResult{}, domain_errors.ErrInvalidInput
	}
	if _, err := value_object.NewCoordinates(reading.Latitude, reading.Longitude); err != nil {
		return entities.TelemetryIngestResult{}, err
	}
	now := time.Now().UTC()
	if reading.RecordedAt.UTC().After(now.Add(15 * time.Minute)) {
		return entities.TelemetryIngestResult{}, domain_errors.ErrInvalidInput
	}

	device, err := s.GetDeviceByCodeUseCase.ExecuteUseCase(ctx, deviceLookup)
	if err != nil {
		return entities.TelemetryIngestResult{}, err
	}

	assignment, err := s.GetActiveAssignmentByDeviceUC.ExecuteUseCase(ctx, device.ID)
	if err != nil {
		return entities.TelemetryIngestResult{}, err
	}

	vehicle, err := s.GetVehicleByIDUseCase.ExecuteUseCase(ctx, assignment.VehicleID)
	if err != nil {
		return entities.TelemetryIngestResult{}, err
	}
	if reading.FuelLevelLiters > vehicle.TankCapacityLiters {
		return entities.TelemetryIngestResult{}, domain_errors.ErrInvalidInput
	}

	reading.DeviceID = device.ID
	reading.DeviceCode = device.DeviceCode
	reading.VehicleID = vehicle.ID
	reading.RecordedAt = reading.RecordedAt.UTC()

	inserted, err := s.InsertTelemetryIdempotentUseCase.ExecuteUseCase(ctx, reading)
	if err != nil {
		return entities.TelemetryIngestResult{}, err
	}
	if !inserted {
		return entities.TelemetryIngestResult{
			EventID:    reading.EventID,
			Duplicate:  true,
			VehicleID:  vehicle.ID,
			DeviceCode: device.DeviceCode,
		}, nil
	}

	recent, err := s.GetRecentTelemetryUseCase.ExecuteUseCase(ctx, vehicle.ID, 20)
	if err != nil {
		return entities.TelemetryIngestResult{}, err
	}

	strategy := s.FuelAutonomyStrategy
	if strategy == nil {
		strategy = &services.BaseConsumptionAutonomyStrategy{}
	}
	prediction, err := strategy.Calculate(services.FuelAutonomyInput{
		TankCapacityLiters: vehicle.TankCapacityLiters,
		CurrentFuelLiters:  reading.FuelLevelLiters,
		AvgConsumptionLPH:  vehicle.AvgConsumptionLPH,
		RecentReadings:     recent,
	})
	if err != nil {
		return entities.TelemetryIngestResult{}, err
	}

	var autonomyPtr *float64
	if prediction.HasSufficientData {
		val := prediction.AutonomyHours
		autonomyPtr = &val
	}

	activeAlert, err := s.GetActiveAlertByVehicleUseCase.ExecuteUseCase(ctx, vehicle.ID, value_object.AlertTypeLowFuelAutonomy)
	if err != nil {
		return entities.TelemetryIngestResult{}, err
	}

	var (
		alertTriggered bool
		alertResolved  bool
		resultingAlert *entities.Alert
		alertIsActive  = activeAlert != nil
	)

	if prediction.HasSufficientData && prediction.ShouldTriggerAlert {
		if activeAlert == nil {
			created, createErr := s.CreateAlertUseCase.ExecuteUseCase(ctx, entities.Alert{
				VehicleID:       vehicle.ID,
				DeviceID:        device.ID,
				DeviceCode:      device.DeviceCode,
				AlertType:       value_object.AlertTypeLowFuelAutonomy,
				Severity:        value_object.AlertSeverityCritical,
				Status:          value_object.AlertStatusActive,
				Message:         fmt.Sprintf("Low fuel autonomy predicted (%.2fh remaining) for vehicle %s", prediction.AutonomyHours, vehicle.Plate),
				AutonomyHours:   prediction.AutonomyHours,
				FuelLevelLiters: reading.FuelLevelLiters,
				TriggeredAt:     now,
			})
			if createErr != nil && !errors.Is(createErr, domain_errors.ErrAlertAlreadyActive) {
				return entities.TelemetryIngestResult{}, createErr
			}
			if createErr == nil {
				alertTriggered = true
				alertIsActive = true
				resultingAlert = &created
			}
		} else {
			resultingAlert = activeAlert
		}
	} else if prediction.HasSufficientData && !prediction.ShouldTriggerAlert && activeAlert != nil {
		resolved, resolveErr := s.ResolveAlertUseCase.ExecuteUseCase(ctx, activeAlert.ID, now)
		if resolveErr != nil && !errors.Is(resolveErr, domain_errors.ErrNotFound) {
			return entities.TelemetryIngestResult{}, resolveErr
		}
		if resolveErr == nil {
			alertResolved = true
			alertIsActive = false
			resultingAlert = &resolved
		}
	}

	healthStatus := services.EvaluateHealthStatus(autonomyPtr, prediction.FuelPercentage, alertIsActive)

	if err := s.UpsertVehicleCurrentStateUseCase.ExecuteUseCase(ctx, entities.VehicleCurrentState{
		VehicleID:              vehicle.ID,
		DeviceID:               device.ID,
		DeviceCode:             device.DeviceCode,
		LastEventID:            reading.EventID,
		Latitude:               reading.Latitude,
		Longitude:              reading.Longitude,
		SpeedKmh:               reading.SpeedKmh,
		FuelLevelLiters:        reading.FuelLevelLiters,
		FuelPercentage:         prediction.FuelPercentage,
		TemperatureCelsius:     reading.TemperatureCelsius,
		EstimatedAutonomyHours: autonomyPtr,
		HealthStatus:           healthStatus,
		RecordedAt:             reading.RecordedAt,
		UpdatedAt:              now,
	}); err != nil {
		return entities.TelemetryIngestResult{}, err
	}

	if err := s.UpdateDeviceStatusUseCase.ExecuteUseCase(ctx, device.ID, value_object.ConnectionStatusOnline, now); err != nil {
		return entities.TelemetryIngestResult{}, err
	}

	if s.PublishEventUseCase != nil {
		s.PublishEventUseCase.ExecuteUseCase(events.DomainEvent{
			Type:       events.EventTypeTelemetryRecorded,
			OccurredAt: now,
			Target:     events.EventTarget{VehicleID: vehicle.ID, DeviceID: device.ID},
			Payload: events.TelemetryRecordedPayload{
				EventID:                reading.EventID,
				VehicleID:              vehicle.ID,
				DeviceID:               device.ID,
				DeviceCode:             device.DeviceCode,
				Latitude:               reading.Latitude,
				Longitude:              reading.Longitude,
				SpeedKmh:               reading.SpeedKmh,
				FuelLevelLiters:        reading.FuelLevelLiters,
				FuelPercentage:         prediction.FuelPercentage,
				TemperatureCelsius:     reading.TemperatureCelsius,
				EstimatedAutonomyHours: autonomyPtr,
				HealthStatus:           healthStatus,
				RecordedAt:             reading.RecordedAt,
			},
		})

		s.PublishEventUseCase.ExecuteUseCase(events.DomainEvent{
			Type:       events.EventTypeDeviceStatusChanged,
			OccurredAt: now,
			Target:     events.EventTarget{VehicleID: vehicle.ID, DeviceID: device.ID},
			Payload: events.DeviceStatusPayload{
				DeviceID:         device.ID,
				DeviceCode:       device.DeviceCode,
				VehicleID:        vehicle.ID,
				ConnectionStatus: value_object.ConnectionStatusOnline,
				LastSeenAt:       now,
			},
		})

		if alertTriggered && resultingAlert != nil {
			s.PublishEventUseCase.ExecuteUseCase(events.DomainEvent{
				Type:       events.EventTypeAlertTriggered,
				OccurredAt: now,
				Target:     events.EventTarget{AdminOnly: true, VehicleID: vehicle.ID, DeviceID: device.ID},
				Payload: events.AlertEventPayload{
					AlertID:         resultingAlert.ID,
					VehicleID:       resultingAlert.VehicleID,
					DeviceID:        resultingAlert.DeviceID,
					DeviceCode:      resultingAlert.DeviceCode,
					AlertType:       resultingAlert.AlertType,
					Severity:        resultingAlert.Severity,
					Status:          resultingAlert.Status,
					Message:         resultingAlert.Message,
					AutonomyHours:   resultingAlert.AutonomyHours,
					FuelLevelLiters: resultingAlert.FuelLevelLiters,
					TriggeredAt:     resultingAlert.TriggeredAt,
				},
			})
		}

		if alertResolved && resultingAlert != nil {
			s.PublishEventUseCase.ExecuteUseCase(events.DomainEvent{
				Type:       events.EventTypeAlertResolved,
				OccurredAt: now,
				Target:     events.EventTarget{AdminOnly: true, VehicleID: vehicle.ID, DeviceID: device.ID},
				Payload: events.AlertEventPayload{
					AlertID:         resultingAlert.ID,
					VehicleID:       resultingAlert.VehicleID,
					DeviceID:        resultingAlert.DeviceID,
					DeviceCode:      resultingAlert.DeviceCode,
					AlertType:       resultingAlert.AlertType,
					Severity:        resultingAlert.Severity,
					Status:          resultingAlert.Status,
					Message:         resultingAlert.Message,
					AutonomyHours:   resultingAlert.AutonomyHours,
					FuelLevelLiters: resultingAlert.FuelLevelLiters,
					TriggeredAt:     resultingAlert.TriggeredAt,
					ResolvedAt:      resultingAlert.ResolvedAt,
				},
			})
		}
	}

	return entities.TelemetryIngestResult{
		EventID:                reading.EventID,
		Duplicate:              false,
		VehicleID:              vehicle.ID,
		DeviceCode:             device.DeviceCode,
		EstimatedAutonomyHours: autonomyPtr,
		FuelPercentage:         prediction.FuelPercentage,
		HealthStatus:           healthStatus,
		AlertTriggered:         alertTriggered,
		AlertResolved:          alertResolved,
		Alert:                  resultingAlert,
	}, nil
}
