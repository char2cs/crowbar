package protocol

import (
	"errors"
	"io"
)

type JSONRPCStdio struct {
	In  JSONRPCInput
	Out io.ReadCloser
}

func (s JSONRPCStdio) Close() error {
	return errors.Join(s.In.Close(), s.Out.Close())
}
