package telemetry_test

import (
	"context"
	telemetrySvc "giandev/ms/application/service_application/telemetry"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/events"
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"time"
)

type stubGetDeviceByCodeUC struct{ device entities.Device }

func (s *stubGetDeviceByCodeUC) ExecuteUseCase(_ context.Context, _ string) (entities.Device, error) {
	return s.device, nil
}

type stubGetActiveAssignmentUC struct {
	assignment entities.VehicleDeviceAssignment
}

func (s *stubGetActiveAssignmentUC) ExecuteUseCase(_ context.Context, _ string) (entities.VehicleDeviceAssignment, error) {
	return s.assignment, nil
}

type stubGetVehicleByIDUC struct{ vehicle entities.Vehicle }

func (s *stubGetVehicleByIDUC) ExecuteUseCase(_ context.Context, _ string) (entities.Vehicle, error) {
	return s.vehicle, nil
}

type stubInsertTelemetryUC struct{ seen map[string]bool }

func (s *stubInsertTelemetryUC) ExecuteUseCase(_ context.Context, r entities.TelemetryReading) (bool, error) {
	if s.seen[r.EventID] {
		return false, nil
	}
	s.seen[r.EventID] = true
	return true, nil
}

type stubGetRecentTelemetryUC struct{ readings []entities.TelemetryReading }

func (s *stubGetRecentTelemetryUC) ExecuteUseCase(_ context.Context, _ string, _ int) ([]entities.TelemetryReading, error) {
	return s.readings, nil
}

type stubUpsertStateUC struct{ lastState entities.VehicleCurrentState }

func (s *stubUpsertStateUC) ExecuteUseCase(_ context.Context, state entities.VehicleCurrentState) error {
	s.lastState = state
	return nil
}

type stubUpdateDeviceStatusUC struct{}

func (s *stubUpdateDeviceStatusUC) ExecuteUseCase(_ context.Context, _ string, _ value_object.ConnectionStatus, _ time.Time) error {
	return nil
}

type stubActiveAlertUC struct{ active *entities.Alert }

func (s *stubActiveAlertUC) ExecuteUseCase(_ context.Context, _ string, _ value_object.AlertType) (*entities.Alert, error) {
	return s.active, nil
}

type stubCreateAlertUC struct {
	createdCount int
	activeRef    **entities.Alert
}

func (s *stubCreateAlertUC) ExecuteUseCase(_ context.Context, alert entities.Alert) (entities.Alert, error) {
	s.createdCount++
	alert.ID = "c4d5e6f7-8a9b-4c0d-ae1f-2b3c4d5e6f01"
	copyAlert := alert
	*s.activeRef = &copyAlert
	return alert, nil
}

type stubResolveAlertUC struct {
	resolvedCount int
	activeRef     **entities.Alert
}

func (s *stubResolveAlertUC) ExecuteUseCase(_ context.Context, _ string, resolvedAt time.Time) (entities.Alert, error) {
	s.resolvedCount++
	resolved := **s.activeRef
	resolved.Status = value_object.AlertStatusResolved
	resolved.ResolvedAt = &resolvedAt
	*s.activeRef = nil
	return resolved, nil
}

type stubPublishEventUC struct{ published []events.DomainEvent }

func (s *stubPublishEventUC) ExecuteUseCase(event events.DomainEvent) {
	s.published = append(s.published, event)
}

type telemetryTestFixture struct {
	service       *telemetrySvc.IngestTelemetryServiceImpl
	stateUC       *stubUpsertStateUC
	createAlertUC *stubCreateAlertUC
	resolveAlert  *stubResolveAlertUC
	publishUC     *stubPublishEventUC
}

func newTelemetryTestFixture() *telemetryTestFixture {
	activeAlertUC := &stubActiveAlertUC{}
	createAlertUC := &stubCreateAlertUC{activeRef: &activeAlertUC.active}
	resolveAlertUC := &stubResolveAlertUC{activeRef: &activeAlertUC.active}
	stateUC := &stubUpsertStateUC{}
	pubUC := &stubPublishEventUC{}

	svc := &telemetrySvc.IngestTelemetryServiceImpl{
		GetDeviceByCodeUseCase:           &stubGetDeviceByCodeUC{device: entities.Device{ID: "8a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c03", DeviceCode: "DEV-718462-RT39"}},
		GetActiveAssignmentByDeviceUC:    &stubGetActiveAssignmentUC{assignment: entities.VehicleDeviceAssignment{VehicleID: "f6c9d4e3-2b5c-4d7e-ae33-3b4c5d6e7f03", DeviceID: "8a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c03"}},
		GetVehicleByIDUseCase:            &stubGetVehicleByIDUC{vehicle: entities.Vehicle{ID: "f6c9d4e3-2b5c-4d7e-ae33-3b4c5d6e7f03", Plate: "EQM-305", TankCapacityLiters: 90, AvgConsumptionLPH: 11.2}},
		InsertTelemetryIdempotentUseCase: &stubInsertTelemetryUC{seen: make(map[string]bool)},
		GetRecentTelemetryUseCase:        &stubGetRecentTelemetryUC{},
		UpsertVehicleCurrentStateUseCase: stateUC,
		UpdateDeviceStatusUseCase:        &stubUpdateDeviceStatusUC{},
		GetActiveAlertByVehicleUseCase:   activeAlertUC,
		CreateAlertUseCase:               createAlertUC,
		ResolveAlertUseCase:              resolveAlertUC,
		PublishEventUseCase:              pubUC,
		FuelAutonomyStrategy:             &services.BaseConsumptionAutonomyStrategy{},
	}

	return &telemetryTestFixture{
		service:       svc,
		stateUC:       stateUC,
		createAlertUC: createAlertUC,
		resolveAlert:  resolveAlertUC,
		publishUC:     pubUC,
	}
}
