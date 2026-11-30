package websocket_test

import (
	"encoding/json"
	"giandev/ms/domain/events"
	"giandev/ms/domain/value_object"
	ws "giandev/ms/presentation/websocket"
	"strings"
	"testing"
	"time"
)

func TestHub_TargetedDelivery_RBACAlerts_And_DeviceMasking(t *testing.T) {
	hub := ws.NewHub()

	adminWeb := &ws.Client{
		ClientID:   "cli-web-bog-laura-9f3a",
		UserID:     "a3f1c8d2-7b4e-4c9a-9f12-8e4b6c1d9a01",
		Role:       value_object.RoleAdmin,
		ClientType: value_object.ClientTypeWeb,
		Send:       make(chan []byte, 4),
	}
	operatorMobile := &ws.Client{
		ClientID:   "cli-mob-ios-andres-4c7e",
		UserID:     "b7d4e2a9-3c1f-4e8b-8a56-2f9c7d3e1b02",
		Role:       value_object.RoleOperator,
		ClientType: value_object.ClientTypeMobile,
		Send:       make(chan []byte, 4),
	}

	hub.Register(adminWeb)
	hub.Register(operatorMobile)

	// 1. Telemetry broadcast masks device_code for operator but not for admin
	hub.DispatchEvent(events.DomainEvent{
		Type:       events.EventTypeTelemetryRecorded,
		OccurredAt: time.Now().UTC(),
		Target:     events.EventTarget{VehicleID: "d4a7b2c1-9e3f-4b5a-8c11-1f2e3d4c5b01", DeviceID: "8a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c01"},
		Payload: events.TelemetryRecordedPayload{
			EventID:    "tel-wnr482-20261129-05",
			VehicleID:  "d4a7b2c1-9e3f-4b5a-8c11-1f2e3d4c5b01",
			DeviceCode: "DEV-847291-XC54",
			SpeedKmh:   58.4,
			RecordedAt: time.Now().UTC(),
		},
	})

	if msg := string(<-adminWeb.Send); !strings.Contains(msg, "DEV-847291-XC54") {
		t.Errorf("expected admin to see full device_code, got %s", msg)
	}
	if msg := string(<-operatorMobile.Send); !strings.Contains(msg, "DEV-****-XC54") || strings.Contains(msg, "DEV-847291-XC54") {
		t.Errorf("expected operator to see masked device_code, got %s", msg)
	}

	// 2. Predictive alert (AdminOnly=true) goes strictly to adminWeb
	hub.DispatchEvent(events.DomainEvent{
		Type:       events.EventTypeAlertTriggered,
		OccurredAt: time.Now().UTC(),
		Target:     events.EventTarget{AdminOnly: true, VehicleID: "f6c9d4e3-2b5c-4d7e-ae33-3b4c5d6e7f03"},
		Payload: events.AlertEventPayload{
			AlertID:    "c4d5e6f7-8a9b-4c0d-ae1f-2b3c4d5e6f01",
			DeviceCode: "DEV-718462-RT39",
			Message:    "Low fuel autonomy predicted (0.60h remaining) for vehicle EQM-305",
		},
	})

	select {
	case raw := <-adminWeb.Send:
		var parsed map[string]any
		if err := json.Unmarshal(raw, &parsed); err != nil || parsed["type"] != "alert_triggered" {
			t.Errorf("unexpected admin alert payload: %s", string(raw))
		}
	default:
		t.Fatal("expected adminWeb to receive alert_triggered")
	}

	select {
	case raw := <-operatorMobile.Send:
		t.Fatalf("operatorMobile must not receive AdminOnly alert, got %s", string(raw))
	default:
	}

	// 3. Targeted notification reaches ONLY the specified mobile client_id
	hub.DispatchEvent(events.DomainEvent{
		Type:       events.EventTypeNotificationDispatch,
		OccurredAt: time.Now().UTC(),
		Target:     events.EventTarget{ClientIDs: []string{"cli-mob-ios-andres-4c7e"}},
		Payload: events.NotificationPayload{
			Title:   "Despacho Ruta Norte",
			Message: "Verificar unidad WNR-482 en Calle 100",
		},
	})

	select {
	case raw := <-operatorMobile.Send:
		if !strings.Contains(string(raw), "Despacho Ruta Norte") {
			t.Errorf("unexpected targeted payload: %s", string(raw))
		}
	default:
		t.Fatal("expected operatorMobile to receive targeted notification")
	}
	select {
	case raw := <-adminWeb.Send:
		t.Fatalf("adminWeb must not receive notification targeted only to mobile client, got %s", string(raw))
	default:
	}
}
