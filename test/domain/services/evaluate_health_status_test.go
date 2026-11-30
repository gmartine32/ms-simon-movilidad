package services_test

import (
	"giandev/ms/domain/services"
	"giandev/ms/domain/value_object"
	"testing"
)

func TestEvaluateHealthStatus_Thresholds(t *testing.T) {
	low := 0.55
	warning := 1.60
	healthy := 6.70

	if got := services.EvaluateHealthStatus(&low, 7.4, true); got != value_object.HealthStatusCriticalAlert {
		t.Errorf("expected CRITICAL_ALERT, got %s", got)
	}
	if got := services.EvaluateHealthStatus(&warning, 16.3, false); got != value_object.HealthStatusLowFuel {
		t.Errorf("expected LOW_FUEL, got %s", got)
	}
	if got := services.EvaluateHealthStatus(&healthy, 68.3, false); got != value_object.HealthStatusNormal {
		t.Errorf("expected NORMAL, got %s", got)
	}
}
