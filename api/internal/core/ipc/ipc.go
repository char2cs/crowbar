package ipc

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/gateway"
)

const DefaultTimeout = 5 * time.Second

func NewClient(
	host string,
) (
	*Client,
	error,
) {
	return NewClientWithTimeout(host, DefaultTimeout)
}

func NewClientWithTimeout(
	host string,
	timeout time.Duration,
) (
	*Client,
	error,
) {
	network, addr := "tcp", strings.TrimPrefix(host, "tcp://")
	if addr == host {
		sock, err := gateway.SocketPath(host)
		if err != nil {
			return nil, fmt.Errorf("ipc: socket path: %w", err)
		}
		network, addr = "unix", sock
	}
	return &Client{http: &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext: func(
				ctx context.Context,
				_ string,
				_ string,
			) (
				net.Conn,
				error,
			) {
				return (&net.Dialer{}).DialContext(ctx, network, addr)
			},
		},
	}}, nil
}
