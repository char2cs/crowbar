package upgrade_test

import (
	"context"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/connection"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/keepalive"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type closingHub struct {
	code   int
	reason string
}

func (h closingHub) Open(
	c *connection.Link,
) (
	transport.Session,
	error,
) {
	c.Push(wire.Ready("e1"))
	c.Close(h.code, h.reason)
	return noSession{}, nil
}

type noSession struct{}

func (noSession) Sub(
	context.Context,
	wire.Request,
) {
}

func (noSession) Unsub(
	string,
) {
}

func (noSession) Close() {}

func TestWsSocket_ClosesTheSocketWithTheCodeAndReason(t *testing.T) {
	tests := []struct {
		name   string
		code   int
		reason string
	}{
		{"resync", wire.CloseResync, "resync"},
		{"going away", connection.CloseGoingAway, "shutting down"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn, _ := dial(t, *websocket.DefaultDialer, serveWire(t, keepalive.Default(), closingHub{tt.code, tt.reason}))

			err := readEnds(t, conn)

			closeErr := &websocket.CloseError{}
			require.ErrorAs(t, err, &closeErr)
			assert.Equal(t, tt.code, closeErr.Code)
			assert.Equal(t, tt.reason, closeErr.Text)
		})
	}
}
