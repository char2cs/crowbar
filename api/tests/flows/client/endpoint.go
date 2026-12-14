package client

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
)

const (
	unixScheme   = "unix://"
	httpScheme   = "http://"
	unixNetwork  = "unix"
	unixBase     = "http://crowbar.local"
	wsHTTPPrefix = "http"
	wsPrefix     = "ws"
)

var ErrUnsupportedAddress = errors.New("client: address must be unix:// or http://")

type Endpoint struct {
	socket string
	base   string
}

func NewEndpoint(
	address string,
) (
	endpoint Endpoint,
	err error,
) {
	if socket, isUnix := strings.CutPrefix(address, unixScheme); isUnix && socket != "" {
		return Endpoint{socket: socket, base: unixBase}, nil
	}
	if strings.HasPrefix(address, httpScheme) {
		return Endpoint{base: strings.TrimSuffix(address, "/")}, nil
	}
	return Endpoint{}, fmt.Errorf("new endpoint: %q: %w", address, ErrUnsupportedAddress)
}

func IsUnixAddress(
	address string,
) bool {
	return strings.HasPrefix(address, unixScheme)
}

func (e Endpoint) IsUnix() bool {
	return e.socket != ""
}

func (e Endpoint) HTTPClient() *http.Client {
	return &http.Client{Transport: &http.Transport{DialContext: e.dial}}
}

func (e Endpoint) Dialer() *websocket.Dialer {
	return &websocket.Dialer{NetDialContext: e.dial}
}

func (e Endpoint) URL(
	path string,
) string {
	return e.base + path
}

func (e Endpoint) WebSocketURL(
	path string,
) string {
	return wsPrefix + strings.TrimPrefix(e.base, wsHTTPPrefix) + path
}

func (e Endpoint) dial(
	ctx context.Context,
	network string,
	address string,
) (
	conn net.Conn,
	err error,
) {
	dialer := &net.Dialer{}
	if e.socket != "" {
		return dialer.DialContext(ctx, unixNetwork, e.socket)
	}
	return dialer.DialContext(ctx, network, address)
}
