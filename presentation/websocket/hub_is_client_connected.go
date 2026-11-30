package websocket

func (h *Hub) IsClientConnected(clientID string) bool {
	h.mu.RLock()
	_, ok := h.clientsByID[clientID]
	h.mu.RUnlock()
	return ok
}
