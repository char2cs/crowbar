package browser_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/browser"
)

const (
	frameBuffer = 8
	waitLimit   = 5 * time.Second
	peerURL     = "/v1/browser/peer"
)

type fakeAccess struct {
	session  *fakeSession
	attached chan *fakeSession
}

func newFakeAccess() *fakeAccess {
	return &fakeAccess{
		session: &fakeSession{
			received: make(chan []byte, frameBuffer),
			closed:   make(chan struct{}),
		},
		attached: make(chan *fakeSession, 1),
	}
}

func (a *fakeAccess) Attach(peer browseraccess.Peer) browseraccess.Session {
	a.session.peer = peer
	a.attached <- a.session
	return a.session
}

func (a *fakeAccess) Do(
	ctx context.Context,
	threadID string,
	op string,
	tabID string,
	args json.RawMessage,
) (
	result json.RawMessage,
	err error,
) {
	return json.RawMessage("null"), nil
}

func (a *fakeAccess) Tabs(threadID string) json.RawMessage {
	return json.RawMessage("[]")
}

type fakeSession struct {
	peer     browseraccess.Peer
	received chan []byte
	closed   chan struct{}
}

func (s *fakeSession) Receive(raw []byte) {
	s.received <- raw
}

func (s *fakeSession) Close() {
	close(s.closed)
}

func newServer(
	t *testing.T,
	access *fakeAccess,
) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	browser.Register(engine.Group("/v1"), access)
	srv := httptest.NewServer(engine)
	t.Cleanup(srv.Close)
	return srv
}

func wsURL(srv *httptest.Server) string {
	return "ws" + strings.TrimPrefix(srv.URL, "http") + peerURL
}

func readHello(
	t *testing.T,
	conn *websocket.Conn,
) {
	t.Helper()
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(waitLimit)))
	var hello map[string]any
	require.NoError(t, conn.ReadJSON(&hello))
	require.Equal(t, "hello", hello["type"], "the daemon speaks first so a peer can report its tabs")
}

func awaitSession(
	t *testing.T,
	access *fakeAccess,
) *fakeSession {
	t.Helper()
	select {
	case s := <-access.attached:
		return s
	case <-time.After(waitLimit):
		require.FailNow(t, "the peer was never attached")
		return nil
	}
}

func awaitClosed(
	t *testing.T,
	s *fakeSession,
) {
	t.Helper()
	select {
	case <-s.closed:
	case <-time.After(waitLimit):
		require.FailNow(t, "the peer session was never closed")
	}
}

type routeCase struct {
	name   string
	path   string
	served bool
}

func TestRegister_ServesTheBrowserPeerSocket(t *testing.T) {
	cases := []routeCase{
		{name: "the peer socket path upgrades", path: peerURL, served: true},
		{name: "another path is not routed", path: "/v1/browser/other", served: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkRoute(t, tc)
		})
	}
}

func checkRoute(
	t *testing.T,
	tc routeCase,
) {
	t.Helper()
	srv := newServer(t, newFakeAccess())
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + tc.path
	conn, resp, err := websocket.DefaultDialer.Dial(url, nil)
	if !tc.served {
		require.Error(t, err)
		require.Nil(t, conn)
		require.Equal(t, http.StatusNotFound, resp.StatusCode)
		require.NoError(t, resp.Body.Close())
		return
	}
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	t.Cleanup(func() { _ = conn.Close() })
	readHello(t, conn)
}
