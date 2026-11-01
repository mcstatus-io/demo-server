package java

import (
	"fmt"
	"io"
)

func readString(r io.Reader) (string, error) {
	length, err := readVarInt(r)

	if err != nil {
		return "", err
	}

	if length < 0 || length > maxPacketLength {
		return "", fmt.Errorf("string: invalid length: %d", length)
	}

	data := make([]byte, length)

	if _, err := io.ReadFull(r, data); err != nil {
		return "", err
	}

	return string(data), nil
}

func writeString(w io.Writer, value string) (err error) {
	if err = writeVarInt(w, int32(len(value))); err != nil {
		return err
	}

	_, err = w.Write([]byte(value))

	return
}
