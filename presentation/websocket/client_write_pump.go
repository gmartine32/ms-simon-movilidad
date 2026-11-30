package websocket

import "time"

const (
	writeWait  = 10 * time.Second
	pingPeriod = 25 * time.Second
)

// WritePump writes queued JSON messages and periodic Ping heartbeats to a WS client.
func (c *Client) WritePump(hub *Hub) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		hub.Unregister(c)
	}()

	for {
		select {
		case msg, ok := <-c.Send:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = WriteFrame(c.Conn, OpCodeClose, nil)
				return
			}
			if err := WriteFrame(c.Conn, OpCodeText, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := WriteFrame(c.Conn, OpCodePing, []byte("hb")); err != nil {
				return
			}
		}
	}
}
