package apiwire

import (
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"
)

type ApidriverWire struct {
	ApidriverCaller
	ApidriverReplier
	apiframe.ApidriverFeed
	io.Closer
}

func NewApidriverWire(
	caller ApidriverCaller,
	replier ApidriverReplier,
	feed apiframe.ApidriverFeed,
	closer io.Closer,
) *ApidriverWire {
	return &ApidriverWire{
		ApidriverCaller:  caller,
		ApidriverReplier: replier,
		ApidriverFeed:    feed,
		Closer:           closer,
	}
}

func NewApidriverJSONRPCWire(conn *jsonrpcconn.JSONRPCConn) *ApidriverWire {
	return NewApidriverWire(conn, conn, conn, conn)
}
