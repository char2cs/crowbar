package jsonrpcwire

import (
	"io"
	"time"
)

type JSONRPCInput interface {
	io.WriteCloser
	SetWriteDeadline(t time.Time) error
}
