package websocket

func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if existing, ok := h.clientsByID[client.ClientID]; ok && existing != client {
		existing.closeOnce.Do(func() {
			close(existing.Send)
			if existing.Conn != nil {
				_ = existing.Conn.Close()
			}
		})
	}

	h.clientsByID[client.ClientID] = client

	if h.byUser[client.UserID] == nil {
		h.byUser[client.UserID] = make(map[string]*Client)
	}
	h.byUser[client.UserID][client.ClientID] = client

	if h.byType[client.ClientType] == nil {
		h.byType[client.ClientType] = make(map[string]*Client)
	}
	h.byType[client.ClientType][client.ClientID] = client
}
