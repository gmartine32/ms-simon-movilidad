package websocket_test

import (
	"giandev/ms/domain/events"
	"giandev/ms/domain/value_object"
	ws "giandev/ms/presentation/websocket"
	"sync"
	"testing"
	"time"
)

func TestHub_SlowClientEvictionAndConcurrentOperations(t *testing.T) {
	hub := ws.NewHub()

	slowDesktop := &ws.Client{
		ClientID:   "cli-pc-ops-camila-8b2d",
		UserID:     "c9e2f5b1-6d8a-4a3c-b174-5a8d9e2f3c03",
		Role:       value_object.RoleViewer,
		ClientType: value_object.ClientTypeDesktop,
		Send:       make(chan []byte, 1),
	}
	slowDesktop.Send <- []byte("full-buffer")
	hub.Register(slowDesktop)

	hub.DispatchEvent(events.DomainEvent{
		Type:       events.EventTypeNotificationDispatch,
		OccurredAt: time.Now().UTC(),
		Payload:    events.NotificationPayload{Title: "Heartbeat", Message: "Ping"},
	})

	if hub.IsClientConnected("cli-pc-ops-camila-8b2d") {
		t.Fatal("expected slow desktop client to be evicted without blocking hub")
	}

	var wg sync.WaitGroup
	for i := 0; i < 25; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := &ws.Client{
				ClientID:   "cli-stress-shared",
				UserID:     "a3f1c8d2-7b4e-4c9a-9f12-8e4b6c1d9a01",
				Role:       value_object.RoleAdmin,
				ClientType: value_object.ClientTypeWeb,
				Send:       make(chan []byte, 4),
			}
			hub.Register(c)
			hub.DispatchEvent(events.DomainEvent{
				Type:       events.EventTypeNotificationDispatch,
				OccurredAt: time.Now().UTC(),
				Payload:    events.NotificationPayload{Title: "Concurrent", Message: "OK"},
			})
			hub.Unregister(c)
		}()
	}
	wg.Wait()
}
