package protocol

import "io"

type apidriverWire struct {
	apidriverCaller
	apidriverReplier
	apidriverFeed
	io.Closer
}

func newApidriverWire(
	caller apidriverCaller,
	replier apidriverReplier,
	feed apidriverFeed,
	closer io.Closer,
) *apidriverWire {
	return &apidriverWire{
		apidriverCaller:  caller,
		apidriverReplier: replier,
		apidriverFeed:    feed,
		Closer:           closer,
	}
}

func newApidriverJSONRPCWire(conn *JSONRPCConn) *apidriverWire {
	return newApidriverWire(conn, conn, conn, conn)
}
