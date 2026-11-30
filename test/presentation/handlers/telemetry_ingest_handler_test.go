package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTelemetryIngestHandler_AcceptsValidPayloadAndBlocksViewer(t *testing.T) {
	fx := newHTTPTestFixture()
	payload, _ := json.Marshal(map[string]any{
		"device_id":   "DEV-847291-XC54",
		"event_id":    "tel-wnr482-20261129-01",
		"latitude":    4.7110,
		"longitude":   -74.0450,
		"speed_kmh":   58.4,
		"fuel_level":  68.3,
		"temperature": 79.1,
		"recorded_at": time.Now().UTC().Format(time.RFC3339),
	})

	t.Run("admin ingests telemetry with 202 Accepted", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry", bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+fx.adminToken)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		fx.engine.ServeHTTP(w, req)
		if w.Code != http.StatusAccepted {
			t.Fatalf("expected 202, got %d body=%s", w.Code, w.Body.String())
		}
	})

	t.Run("viewer cannot ingest telemetry and receives 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/telemetry", bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+fx.viewerToken)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		fx.engine.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for viewer, got %d", w.Code)
		}
	})
}
