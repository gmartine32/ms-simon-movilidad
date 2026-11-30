package websocket

import (
	"giandev/ms/domain/events"
	"giandev/ms/domain/value_object"
)

// DispatchEvent routes a domain event to matching WebSocket clients (by client_id, user_id,
// client_type, vehicle/device subscription, and RBAC), masking device codes per client role
// and dropping slow clients without blocking the hub.
func (h *Hub) DispatchEvent(event events.DomainEvent) {
	var slowClients []*Client

	h.mu.RLock()
	for _, client := range h.clientsByID {
		if !MatchesTarget(client, event.Target) {
			continue
		}
		if event.Target.AdminOnly && client.Role != value_object.RoleAdmin {
			continue
		}

		msg, err := MarshalEventForRole(event, client.Role)
		if err != nil {
			continue
		}

		select {
		case client.Send <- msg:
		default:
			slowClients = append(slowClients, client)
		}
	}
	h.mu.RUnlock()

	for _, slow := range slowClients {
		h.Unregister(slow)
	}
}
