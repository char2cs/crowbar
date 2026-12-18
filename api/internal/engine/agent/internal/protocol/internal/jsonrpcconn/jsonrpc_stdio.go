package jsonrpcconn

import (
	"errors"
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"
)

type JSONRPCStdio struct {
	In  jsonrpcwire.JSONRPCInput
	Out io.ReadCloser
}

func (s JSONRPCStdio) Close() error {
	return errors.Join(s.In.Close(), s.Out.Close())
}
