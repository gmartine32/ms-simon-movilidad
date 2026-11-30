package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVehiclesHandler_RBACAndDeviceMasking(t *testing.T) {
	fx := newHTTPTestFixture()

	t.Run("unauthenticated request is rejected with 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/vehicles", nil)
		w := httptest.NewRecorder()
		fx.engine.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", w.Code)
		}
	})

	t.Run("viewer receives masked device_code DEV-****-XC54", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/vehicles", nil)
		req.Header.Set("Authorization", "Bearer "+fx.viewerToken)
		w := httptest.NewRecorder()
		fx.engine.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if !strings.Contains(w.Body.String(), "DEV-****-XC54") || strings.Contains(w.Body.String(), "DEV-847291-XC54") {
			t.Fatalf("expected masked device_code for viewer, got %s", w.Body.String())
		}
	})

	t.Run("admin receives unmasked device_code DEV-847291-XC54", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/vehicles", nil)
		req.Header.Set("Authorization", "Bearer "+fx.adminToken)
		w := httptest.NewRecorder()
		fx.engine.ServeHTTP(w, req)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "DEV-847291-XC54") {
			t.Fatalf("expected full device_code for admin, got status=%d body=%s", w.Code, w.Body.String())
		}
	})
}
