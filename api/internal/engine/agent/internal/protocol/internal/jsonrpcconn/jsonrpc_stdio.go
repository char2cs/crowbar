package jsonrpcconn

import (
	"errors"
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"
)

type Stdio struct {
	In  jsonrpcwire.Input
	Out io.ReadCloser
}

func (s Stdio) Close() error {
	return errors.Join(s.In.Close(), s.Out.Close())
}
