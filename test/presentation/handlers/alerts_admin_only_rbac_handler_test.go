package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAlertsHandler_StrictlyAdminOnly(t *testing.T) {
	fx := newHTTPTestFixture()

	t.Run("viewer is forbidden with 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts", nil)
		req.Header.Set("Authorization", "Bearer "+fx.viewerToken)
		w := httptest.NewRecorder()
		fx.engine.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for viewer, got %d", w.Code)
		}
	})

	t.Run("operator is forbidden with 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts", nil)
		req.Header.Set("Authorization", "Bearer "+fx.operatorToken)
		w := httptest.NewRecorder()
		fx.engine.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for operator, got %d", w.Code)
		}
	})

	t.Run("admin receives 200 OK with alerts", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts", nil)
		req.Header.Set("Authorization", "Bearer "+fx.adminToken)
		w := httptest.NewRecorder()
		fx.engine.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 for admin, got %d", w.Code)
		}
	})
}
