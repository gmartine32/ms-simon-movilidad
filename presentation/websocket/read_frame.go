package websocket

import (
	"encoding/binary"
	"fmt"
	"io"
)

const maxFramePayloadBytes = 64 * 1024

// ReadFrame reads a single RFC 6455 frame from a client connection (supporting masked payloads).
func ReadFrame(r io.Reader) (byte, []byte, error) {
	var firstTwo [2]byte
	if _, err := io.ReadFull(r, firstTwo[:]); err != nil {
		return 0, nil, err
	}

	opcode := firstTwo[0] & 0x0F
	masked := (firstTwo[1] & 0x80) != 0
	length := uint64(firstTwo[1] & 0x7F)

	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}

	if length > maxFramePayloadBytes {
		return 0, nil, fmt.Errorf("websocket frame too large")
	}

	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(r, maskKey[:]); err != nil {
			return 0, nil, err
		}
	}

	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return 0, nil, err
		}
	}

	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}

	return opcode, payload, nil
}
