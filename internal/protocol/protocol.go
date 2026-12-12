package protocol

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const Version = 1

const MaxLine = 4 << 20

type Hello struct {
	Protocol int    `json:"protocol"`
	Version  string `json:"version"`
	Stamp    string `json:"stamp"`
	Error    string `json:"error,omitempty"`
	Handover bool   `json:"handover,omitempty"`
	Reader   bool   `json:"reader,omitempty"`
}

func Write[T Hello | Message](writer io.Writer, value T) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("heavy: encoding %#v: %w", value, err)
	}
	_, err = writer.Write(append(data, '\n'))
	return err
}

func ReadHello(reader *bufio.Reader) (Hello, error) {
	line, err := readLine(reader)
	if err != nil {
		return Hello{}, err
	}
	var number struct {
		Protocol int `json:"protocol"`
	}
	if err := json.Unmarshal(line, &number); err != nil {
		return Hello{}, fmt.Errorf("heavy: expected a hello of protocol %d, got %s: %w", Version, line, err)
	}
	if number.Protocol != Version {
		return Hello{Protocol: number.Protocol}, nil
	}
	var hello Hello
	if err := json.Unmarshal(line, &hello); err != nil {
		return Hello{}, fmt.Errorf("heavy: expected a hello of protocol %d, got %s: %w", Version, line, err)
	}
	return hello, nil
}

func readLine(reader *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		chunk, err := reader.ReadSlice('\n')
		line = append(line, chunk...)
		if len(line) > MaxLine+1 {
			return nil, fmt.Errorf("heavy: a line from the other side is longer than %d bytes", MaxLine)
		}
		switch {
		case err == nil:
			return bytes.TrimSuffix(line, []byte("\n")), nil
		case errors.Is(err, bufio.ErrBufferFull):
		case errors.Is(err, io.EOF) && len(line) == 0:
			return nil, io.EOF
		default:
			return nil, fmt.Errorf("heavy: reading from the other side after %.100q: %w", line, err)
		}
	}
}
