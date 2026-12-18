package jsonrpcwire

import (
	"io"
	"time"
)

type Input interface {
	io.WriteCloser
	SetWriteDeadline(t time.Time) error
}
