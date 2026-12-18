package wsconn

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/connectref"

	"github.com/gorilla/websocket"
)

const wsconnDialAttempts = 2

func DialWsconn(
	ctx context.Context,
	resolve func(context.Context) (connectref.ConnectEndpoint, error),
) (
	transport *WsconnTransport,
	err error,
) {
	for range wsconnDialAttempts {
		endpoint, resolveErr := resolve(ctx)
		if resolveErr != nil {
			return nil, fmt.Errorf("wsconn: resolve endpoint: %w", resolveErr)
		}
		socket, dialErr := dialWsconnOnce(ctx, endpoint)
		if dialErr == nil {
			return newWsconnTransport(socket), nil
		}
		err = dialErr
	}
	return nil, err
}

func dialWsconnOnce(
	ctx context.Context,
	endpoint connectref.ConnectEndpoint,
) (
	socket *websocket.Conn,
	err error,
) {
	dialer := websocket.Dialer{Subprotocols: endpoint.Protocols, HandshakeTimeout: wsconnWriteTimeout}
	socket, resp, err := dialer.DialContext(ctx, endpoint.URL, endpoint.Header)
	if resp != nil && resp.Body != nil {
		if closeErr := resp.Body.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}
	if err != nil {
		return nil, fmt.Errorf("wsconn: dial: %w", err)
	}
	return socket, nil
}
