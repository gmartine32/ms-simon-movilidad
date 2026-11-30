package handlers_test

import (
	"context"
	"giandev/ms/domain/entities"
	"giandev/ms/domain/value_object"
	"giandev/ms/infrastructure/security"
	"giandev/ms/presentation/boostrap"
	"giandev/ms/presentation/container"
	ws "giandev/ms/presentation/websocket"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type stubLoginSvc struct{}

func (s *stubLoginSvc) ExecuteService(_ context.Context, email, _ string) (entities.AuthResult, error) {
	return entities.AuthResult{
		Token:     "signed-mock-jwt",
		ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
		User: entities.User{
			ID:       "a3f1c8d2-7b4e-4c9a-9f12-8e4b6c1d9a01",
			Email:    email,
			FullName: "Laura Mendoza Vargas",
			Role:     value_object.RoleAdmin,
			IsActive: true,
		},
	}, nil
}

type stubListVehiclesSvc struct{ items []entities.VehicleWithState }

func (s *stubListVehiclesSvc) ExecuteService(_ context.Context) ([]entities.VehicleWithState, error) {
	return s.items, nil
}

type stubListAlertsSvc struct{ items []entities.Alert }

func (s *stubListAlertsSvc) ExecuteService(_ context.Context, _ string) ([]entities.Alert, error) {
	return s.items, nil
}

type stubIngestTelemetrySvc struct {
	res entities.TelemetryIngestResult
}

func (s *stubIngestTelemetrySvc) ExecuteService(_ context.Context, _ entities.TelemetryReading) (entities.TelemetryIngestResult, error) {
	return s.res, nil
}

type httpTestFixture struct {
	engine        *gin.Engine
	adminToken    string
	operatorToken string
	viewerToken   string
}

func newHTTPTestFixture() *httpTestFixture {
	gin.SetMode(gin.TestMode)
	_ = os.Setenv("CORS_ORIGINS", "*")

	secret := []byte("simon-movilidad-http-test-secret-32b")
	gen := &security.JWTGeneratorHS256Impl{Secret: secret}
	val := &security.JWTValidatorHS256Impl{Secret: secret}

	now := time.Now().UTC()
	adminToken, _ := gen.ExecuteImpl(entities.AuthClaims{
		Subject: "a3f1c8d2-7b4e-4c9a-9f12-8e4b6c1d9a01", Email: "admin@simonmovilidad.com", Role: value_object.RoleAdmin,
		IssuedAt: now, ExpiresAt: now.Add(time.Hour),
	})
	operatorToken, _ := gen.ExecuteImpl(entities.AuthClaims{
		Subject: "b7d4e2a9-3c1f-4e8b-8a56-2f9c7d3e1b02", Email: "operator@simonmovilidad.com", Role: value_object.RoleOperator,
		IssuedAt: now, ExpiresAt: now.Add(time.Hour),
	})
	viewerToken, _ := gen.ExecuteImpl(entities.AuthClaims{
		Subject: "c9e2f5b1-6d8a-4a3c-b174-5a8d9e2f3c03", Email: "viewer@simonmovilidad.com", Role: value_object.RoleViewer,
		IssuedAt: now, ExpiresAt: now.Add(time.Hour),
	})

	c := &container.IoTContainer{
		TokenValidator: val,
		Hub:            ws.NewHub(),
		LoginService:   &stubLoginSvc{},
		ListVehiclesService: &stubListVehiclesSvc{items: []entities.VehicleWithState{
			{
				Vehicle:      entities.Vehicle{ID: "d4a7b2c1-9e3f-4b5a-8c11-1f2e3d4c5b01", Plate: "WNR-482", Brand: "Chevrolet", Model: "NHR Reward"},
				ActiveDevice: &entities.Device{ID: "8a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c01", DeviceCode: "DEV-847291-XC54", ConnectionStatus: value_object.ConnectionStatusOnline},
			},
		}},
		ListAlertsService: &stubListAlertsSvc{items: []entities.Alert{
			{ID: "c4d5e6f7-8a9b-4c0d-ae1f-2b3c4d5e6f01", VehicleID: "f6c9d4e3-2b5c-4d7e-ae33-3b4c5d6e7f03", DeviceCode: "DEV-718462-RT39", Status: value_object.AlertStatusActive},
		}},
		IngestTelemetryService: &stubIngestTelemetrySvc{res: entities.TelemetryIngestResult{
			EventID: "tel-wnr482-20261129-01", VehicleID: "d4a7b2c1-9e3f-4b5a-8c11-1f2e3d4c5b01", DeviceCode: "DEV-847291-XC54", HealthStatus: value_object.HealthStatusNormal,
		}},
	}

	return &httpTestFixture{
		engine:        boostrap.BuildEngine(c),
		adminToken:    adminToken,
		operatorToken: operatorToken,
		viewerToken:   viewerToken,
	}
}
