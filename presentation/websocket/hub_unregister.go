package websocket

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	current, ok := h.clientsByID[client.ClientID]
	if !ok || current != client {
		return
	}
	delete(h.clientsByID, client.ClientID)

	if userClients, exists := h.byUser[client.UserID]; exists {
		delete(userClients, client.ClientID)
		if len(userClients) == 0 {
			delete(h.byUser, client.UserID)
		}
	}

	if typeClients, exists := h.byType[client.ClientType]; exists {
		delete(typeClients, client.ClientID)
		if len(typeClients) == 0 {
			delete(h.byType, client.ClientType)
		}
	}

	client.closeOnce.Do(func() {
		close(client.Send)
		if client.Conn != nil {
			_ = client.Conn.Close()
		}
	})
}
