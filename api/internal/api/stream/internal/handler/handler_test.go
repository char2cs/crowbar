package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/handler"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/keepalive"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func serveWire(
	t *testing.T,
	keep keepalive.Keepalive,
	hub conn.HandlerHub,
) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/v1/stream", handler.NewHandler(hub, keep).Stream)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/v1/stream"
}

func dial(
	t *testing.T,
	dialer websocket.Dialer,
	url string,
) (
	*websocket.Conn,
	string,
) {
	t.Helper()
	conn, resp, err := dialer.Dial(url, nil)
	require.NoError(t, err)
	extensions := resp.Header.Get("Sec-WebSocket-Extensions")
	require.NoError(t, resp.Body.Close())
	t.Cleanup(func() { _ = conn.Close() })
	return conn, extensions
}

func readEnds(
	t *testing.T,
	conn *websocket.Conn,
) error {
	t.Helper()
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return err
		}
	}
}

func TestHandler_ServesReadyThenASubscribedScope(t *testing.T) {
	hub := newFakeHub()
	conn, _ := dial(t, *websocket.DefaultDialer, serveWire(t, keepalive.DefaultKeepalive(), hub))

	var ready event.Frame
	require.NoError(t, conn.ReadJSON(&ready))
	require.NoError(t, conn.WriteJSON(event.Request{Op: event.OpSub, Scope: "projects"}))
	var synced event.Frame

	require.NoError(t, conn.ReadJSON(&synced))
	assert.Equal(t, event.Ready("e1"), ready)
	assert.Equal(t, event.Synced("projects"), synced)
}

func TestHandler_NegotiatesPermessageDeflateWithAClientThatOffersIt(t *testing.T) {
	conn, extensions := dial(t, websocket.Dialer{EnableCompression: true}, serveWire(t, keepalive.DefaultKeepalive(), newFakeHub()))

	var ready event.Frame
	require.NoError(t, conn.ReadJSON(&ready))
	assert.Contains(t, extensions, "permessage-deflate")
	assert.Equal(t, event.Ready("e1"), ready)
}

func TestHandler_RefusesACrossOriginUpgrade(t *testing.T) {
	url := serveWire(t, keepalive.DefaultKeepalive(), newFakeHub())

	_, resp, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": {"https://evil.example"}})

	require.Error(t, err)
	require.NotNil(t, resp)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestHandler_AnOversizeMessageClosesTheSocket(t *testing.T) {
	conn, _ := dial(t, *websocket.DefaultDialer, serveWire(t, keepalive.DefaultKeepalive(), newFakeHub()))
	require.NoError(t, conn.WriteJSON(event.Request{Op: event.OpSub, Scope: strings.Repeat("x", 2048)}))

	err := readEnds(t, conn)

	assert.True(t, websocket.IsCloseError(err, websocket.CloseMessageTooBig), "%v", err)
}

func TestHandler_ARequestThatIsNotJSONClosesWithUnsupportedData(t *testing.T) {
	conn, _ := dial(t, *websocket.DefaultDialer, serveWire(t, keepalive.DefaultKeepalive(), newFakeHub()))
	require.NoError(t, conn.WriteMessage(websocket.TextMessage, []byte("not json")))

	err := readEnds(t, conn)

	assert.True(t, websocket.IsCloseError(err, websocket.CloseUnsupportedData), "%v", err)
}

func TestHandler_APeerThatNeverPongsIsClosed(t *testing.T) {
	keep := keepalive.Keepalive{Ping: shortPing, Pong: shortPong, Write: controlWindow}
	conn, _ := dial(t, *websocket.DefaultDialer, serveWire(t, keep, newFakeHub()))
	conn.SetPingHandler(func(string) error { return nil })

	require.Error(t, readEnds(t, conn))
}

func TestHandler_ARefusedConnectionEndsTheSocket(t *testing.T) {
	hub := newFakeHub()
	hub.err = problem.ErrUnavailable
	conn, _ := dial(t, *websocket.DefaultDialer, serveWire(t, keepalive.DefaultKeepalive(), hub))
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(controlWindow)))

	require.Error(t, readEnds(t, conn))
}
