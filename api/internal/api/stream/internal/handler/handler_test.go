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

	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/handler"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/keepalive"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func serveWire(
	t *testing.T,
	keep keepalive.Keepalive,
	hub dispatch.HandlerHub,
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

const (
	pingsExpected = 20
	shortPing     = time.Millisecond
	shortPong     = 200 * time.Millisecond
	controlWindow = time.Second
)

type fakeHub struct {
	err     error
	opening []event.Frame
	conn    chan *conn.Connection
	session *fakeSession
}

func newFakeHub() *fakeHub {
	return &fakeHub{
		opening: []event.Frame{event.Ready("e1")},
		conn:    make(chan *conn.Connection, 1),
		session: &fakeSession{
			subs:  make(chan event.Request, 8),
			unsub: make(chan string, 8),
			shut:  make(chan struct{}),
		},
	}
}

func (h *fakeHub) Open(
	c *conn.Connection,
) (
	dispatch.DispatchSession,
	error,
) {
	if h.err != nil {
		return nil, h.err
	}
	h.session.conn = c
	h.conn <- c
	for _, f := range h.opening {
		c.Push(f)
	}
	return h.session, nil
}

type fakeSession struct {
	conn  *conn.Connection
	subs  chan event.Request
	unsub chan string
	shut  chan struct{}
}

func (s *fakeSession) Sub(
	_ context.Context,
	req event.Request,
) {
	s.subs <- req
	s.conn.Push(event.Synced(req.Scope))
}

func (s *fakeSession) Unsub(
	scope string,
) {
	s.unsub <- scope
}

func (s *fakeSession) Close() {
	close(s.shut)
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
