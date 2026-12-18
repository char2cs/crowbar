package apiframe

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"
)

type ApidriverFeed interface {
	Frames() <-chan jsonrpcwire.JSONRPCFrame
	Overflowed() bool
}
