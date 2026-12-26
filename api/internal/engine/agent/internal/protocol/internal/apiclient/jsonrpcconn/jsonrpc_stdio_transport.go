package jsonrpcconn

import (
	"bufio"
	"bytes"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
)

const jsonrpcWriteTimeout = 10 * time.Second

type jsonrpcStdioTransport struct {
	connectref.Stdio
	lines *bufio.Reader
}

func (s *jsonrpcStdioTransport) Send(msg []byte) error {
	if err := s.In.SetWriteDeadline(time.Now().Add(jsonrpcWriteTimeout)); err != nil {
		return fmt.Errorf("jsonrpc: write deadline: %w", err)
	}
	if _, err := s.In.Write(append(msg, '\n')); err != nil {
		return fmt.Errorf("jsonrpc: write: %w", err)
	}
	return nil
}

func (s *jsonrpcStdioTransport) Recv() (
	msg []byte,
	err error,
) {
	for {
		line, readErr := s.lines.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 {
			return line, nil
		}
		if readErr != nil {
			return nil, fmt.Errorf("jsonrpc: read: %w", readErr)
		}
	}
}
