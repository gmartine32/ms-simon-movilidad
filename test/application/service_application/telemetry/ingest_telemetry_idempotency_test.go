package telemetry_test

import (
	"context"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"testing"
	"time"
)

func TestIngestTelemetryService_IdempotencyAndValidation(t *testing.T) {
	fx := newTelemetryTestFixture()
	now := time.Now().UTC()

	reading := entities.TelemetryReading{
		EventID:            "tel-eqm305-20261129-001",
		DeviceCode:         "DEV-718462-RT39",
		Latitude:           4.6335,
		Longitude:          -74.1305,
		SpeedKmh:           44.5,
		FuelLevelLiters:    42.0,
		TemperatureCelsius: 79.0,
		RecordedAt:         now,
	}

	t.Run("first telemetry packet is ingested and publishes events", func(t *testing.T) {
		res, err := fx.service.ExecuteService(context.Background(), reading)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Duplicate || len(fx.publishUC.published) == 0 {
			t.Fatalf("expected non-duplicate ingestion with published events, got %+v", res)
		}
	})

	t.Run("duplicate event_id is ignored idempotently without extra side effects", func(t *testing.T) {
		before := len(fx.publishUC.published)
		res, err := fx.service.ExecuteService(context.Background(), reading)
		if err != nil || !res.Duplicate || len(fx.publishUC.published) != before {
			t.Fatalf("expected duplicate ignored with no new events, got res=%+v err=%v", res, err)
		}
	})

	t.Run("invalid coordinates are rejected with ErrInvalidInput", func(t *testing.T) {
		bad := reading
		bad.EventID = "tel-eqm305-bad-coords"
		bad.Latitude = 145.0
		_, err := fx.service.ExecuteService(context.Background(), bad)
		if err != domain_errors.ErrInvalidInput {
			t.Errorf("expected ErrInvalidInput, got %v", err)
		}
	})
}
