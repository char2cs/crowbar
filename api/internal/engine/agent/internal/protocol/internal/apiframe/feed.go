package apiframe

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"
)

type Feed interface {
	Frames() <-chan jsonrpcwire.Frame
	Overflowed() bool
}
