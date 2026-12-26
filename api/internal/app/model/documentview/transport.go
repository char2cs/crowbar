package documentview

import (
	"context"
	"net"
	"net/http"
)

type Transport int

const (
	TransportRemote Transport = iota
	TransportLocal
)

const unixNetwork = "unix"

func TransportOf(
	ctx context.Context,
) (
	transport Transport,
) {
	addr, ok := ctx.Value(http.LocalAddrContextKey).(net.Addr)
	if ok && addr.Network() == unixNetwork {
		return TransportLocal
	}
	return TransportRemote
}
