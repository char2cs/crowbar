package apiwire

import (
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"
)

type Wire struct {
	Caller
	Replier
	apiframe.Feed
	io.Closer
}

func NewWire(
	caller Caller,
	replier Replier,
	feed apiframe.Feed,
	closer io.Closer,
) *Wire {
	return &Wire{
		Caller:  caller,
		Replier: replier,
		Feed:    feed,
		Closer:  closer,
	}
}

func NewJSONRPCWire(conn *jsonrpcconn.Conn) *Wire {
	return NewWire(conn, conn, conn, conn)
}
