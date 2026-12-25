package sandbox

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net"
	"strconv"
)

const (
	loopback        = "127.0.0.1"
	anyInterface    = "0.0.0.0"
	tcpNetwork      = "tcp"
	deviceHostFlag  = "tcp://0.0.0.0:%d"
	deviceScheme    = "https://"
	firstDevicePort = 10000
	devicePorts     = 20000
)

var ErrNoFreePort = errors.New("engine: every device port is taken")

func FreePort(
	ctx context.Context,
) (
	port int,
	err error,
) {
	start, err := rand.Int(rand.Reader, big.NewInt(devicePorts))
	if err != nil {
		return 0, fmt.Errorf("free port: %w", err)
	}
	for step := range devicePorts {
		port = firstDevicePort + (int(start.Int64())+step)%devicePorts
		if bindable(ctx, port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("free port: %w", ErrNoFreePort)
}

func bindable(
	ctx context.Context,
	port int,
) bool {
	address := net.JoinHostPort(anyInterface, strconv.Itoa(port))
	listener, err := (&net.ListenConfig{}).Listen(ctx, tcpNetwork, address)
	if err != nil {
		return false
	}
	return listener.Close() == nil
}

func DeviceListener(
	port int,
) (
	hostFlag string,
	url string,
) {
	return fmt.Sprintf(deviceHostFlag, port), deviceScheme + net.JoinHostPort(loopback, strconv.Itoa(port))
}
