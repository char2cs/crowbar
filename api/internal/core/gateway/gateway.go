package gateway

import (
	"fmt"
	"net"
	"strings"
)

func New(
	host string,
	socket string,
) (
	[]net.Listener,
	error,
) {
	switch {
	case host == "unix://":
		return bind("unix://" + socket)
	case strings.HasPrefix(host, "unix://"), strings.HasPrefix(host, "tcp://") && !Exposed(host):
		return bind(host)
	case Exposed(host):
		return nil, fmt.Errorf("gateway: %q is network-exposed and is served by the device listener", host)
	default:
		return nil, fmt.Errorf("unsupported host scheme %q: use unix:// or tcp://", host)
	}
}

func Exposed(host string) bool {
	return strings.HasPrefix(host, "tcp://") && IsNetworkExposed(host)
}

func bind(
	addr string,
) (
	[]net.Listener,
	error,
) {
	listen := NewSocket
	if !strings.HasPrefix(addr, "unix://") {
		listen = tcpNoIdentity
	}
	ln, err := listen(addr)
	if err != nil {
		return nil, err
	}
	return []net.Listener{ln}, nil
}

func tcpNoIdentity(
	addr string,
) (
	net.Listener,
	error,
) {
	return NewTCP(addr, nil)
}
