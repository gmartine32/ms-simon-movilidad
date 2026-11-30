package websocket

import (
	"encoding/json"
	"time"
)

const readPongWait = 60 * time.Second

// ReadPump reads control frames (pong/close/ping) and subscription messages from a WS client.
func (c *Client) ReadPump(hub *Hub) {
	defer hub.Unregister(c)

	for {
		_ = c.Conn.SetReadDeadline(time.Now().Add(readPongWait))
		opcode, payload, err := ReadFrame(c.Conn)
		if err != nil {
			return
		}

		switch opcode {
		case OpCodeClose:
			return
		case OpCodePing:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			_ = WriteFrame(c.Conn, OpCodePong, payload)
		case OpCodePong:
			continue
		case OpCodeText:
			var cmd struct {
				Action     string   `json:"action"`
				VehicleIDs []string `json:"vehicle_ids"`
				DeviceIDs  []string `json:"device_ids"`
			}
			if err := json.Unmarshal(payload, &cmd); err == nil {
				if cmd.Action == "subscribe" {
					c.SetSubscriptions(cmd.VehicleIDs, cmd.DeviceIDs)
				} else if cmd.Action == "unsubscribe" {
					c.SetSubscriptions(nil, nil)
				}
			}
		}
	}
}
