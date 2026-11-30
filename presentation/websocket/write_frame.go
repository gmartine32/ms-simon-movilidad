package websocket

import (
	"encoding/binary"
	"io"
)

const (
	OpCodeText  byte = 0x1
	OpCodeClose byte = 0x8
	OpCodePing  byte = 0x9
	OpCodePong  byte = 0xA
)

// WriteFrame writes a server-to-client (unmasked) RFC 6455 WebSocket frame.
func WriteFrame(w io.Writer, opcode byte, payload []byte) error {
	header := make([]byte, 0, 10)
	header = append(header, 0x80|opcode)

	n := len(payload)
	switch {
	case n <= 125:
		header = append(header, byte(n))
	case n <= 65535:
		header = append(header, 126, byte(n>>8), byte(n))
	default:
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		header = append(header, 127)
		header = append(header, ext[:]...)
	}

	if _, err := w.Write(header); err != nil {
		return err
	}
	if n > 0 {
		_, err := w.Write(payload)
		return err
	}
	return nil
}
