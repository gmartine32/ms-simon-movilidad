package websocket

func (c *Client) SetSubscriptions(vehicleIDs, deviceIDs []string) {
	c.subMu.Lock()
	defer c.subMu.Unlock()

	c.vehicleIDs = make(map[string]struct{}, len(vehicleIDs))
	for _, id := range vehicleIDs {
		if id != "" {
			c.vehicleIDs[id] = struct{}{}
		}
	}

	c.deviceIDs = make(map[string]struct{}, len(deviceIDs))
	for _, id := range deviceIDs {
		if id != "" {
			c.deviceIDs[id] = struct{}{}
		}
	}
}
