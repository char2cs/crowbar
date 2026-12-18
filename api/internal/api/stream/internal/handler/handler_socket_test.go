package handler_test

import (
	"context"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/keepalive"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type closingHub struct {
	code   int
	reason string
}

func (h closingHub) Open(
	c *conn.Connection,
) (
	dispatch.DispatchSession,
	error,
) {
	c.Push(event.Ready("e1"))
	c.Close(h.code, h.reason)
	return noSession{}, nil
}

type noSession struct{}

func (noSession) Sub(
	context.Context,
	event.Request,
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
		{"resync", event.CloseResync, "resync"},
		{"going away", conn.CloseGoingAway, "shutting down"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn, _ := dial(t, *websocket.DefaultDialer, serveWire(t, keepalive.DefaultKeepalive(), closingHub{tt.code, tt.reason}))

			err := readEnds(t, conn)

			closeErr := &websocket.CloseError{}
			require.ErrorAs(t, err, &closeErr)
			assert.Equal(t, tt.code, closeErr.Code)
			assert.Equal(t, tt.reason, closeErr.Text)
		})
	}
}
