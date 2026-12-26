package wsconn

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/jsonrpcwire"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"

	"github.com/gorilla/websocket"
)

const dialAttempts = 2

func Dial(
	ctx context.Context,
	resolve func(context.Context) (connectref.Target, error),
) (
	transport jsonrpcwire.Transport,
	err error,
) {
	for range dialAttempts {
		endpoint, resolveErr := resolve(ctx)
		if resolveErr != nil {
			return nil, fmt.Errorf("wsconn: resolve endpoint: %w", resolveErr)
		}
		ws, dialErr := dialWsconnOnce(ctx, endpoint)
		if dialErr == nil {
			return newWsconnTransport(ws), nil
		}
		err = dialErr
	}
	return nil, err
}

func dialWsconnOnce(
	ctx context.Context,
	endpoint connectref.Target,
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
