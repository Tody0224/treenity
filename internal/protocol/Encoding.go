package protocol

import (
	"encoding/binary"
	"fmt"
	"io"
)

func WriteFrame(writer io.Writer, req_type uint8, payload []byte) error {
	const (
		HeaderSize = 5
		MaxPayload = 16 * 1024 * 1024
	)

	if len(payload) > MaxPayload {
		return fmt.Errorf("Payload too large (%d).\nMax Payload: %d", len(payload), MaxPayload)
	}

	var header [HeaderSize]byte

	header[0] = req_type
	binary.LittleEndian.PutUint32(header[1:5], uint32(len(payload)))

	_, err := writer.Write(header[:])
	if err != nil {
		return err
	}

	if len(payload) > 0 {
		_, err := writer.Write(payload)
		if err != nil {
			return err
		}
	}

	return nil
}
