package sandbox

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
)

const (
	loopback       = "127.0.0.1"
	loopbackAny    = "127.0.0.1:0"
	tcpNetwork     = "tcp"
	deviceHostFlag = "tcp://0.0.0.0:%d"
	deviceScheme   = "https://"
)

var ErrNotTCP = errors.New("engine: listener has no TCP address")

func FreePort(
	ctx context.Context,
) (
	port int,
	err error,
) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, tcpNetwork, loopbackAny)
	if err != nil {
		return 0, fmt.Errorf("free port: %w", err)
	}
	address, isTCP := listener.Addr().(*net.TCPAddr)
	if !isTCP {
		return 0, errors.Join(fmt.Errorf("free port: %w", ErrNotTCP), listener.Close())
	}
	return address.Port, listener.Close()
}

func DeviceListener(
	port int,
) (
	hostFlag string,
	url string,
) {
	return fmt.Sprintf(deviceHostFlag, port), deviceScheme + net.JoinHostPort(loopback, strconv.Itoa(port))
}
