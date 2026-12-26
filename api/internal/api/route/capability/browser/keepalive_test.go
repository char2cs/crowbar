package browser_test

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/browser"
)

const (
	pingInterval = 10 * time.Millisecond
	pongDeadline = 100 * time.Millisecond
	pingBuffer   = 16
	answersWant  = 3
)

type keepaliveCase struct {
	name    string
	answers bool
}

func TestKeepalive_DropsAPeerThatStopsAnsweringPings(t *testing.T) {
	cases := []keepaliveCase{
		{name: "a silent peer is dropped at the pong deadline", answers: false},
		{name: "a peer that answers pings stays attached", answers: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkKeepalive(t, tc)
		})
	}
}

func checkKeepalive(
	t *testing.T,
	tc keepaliveCase,
) {
	t.Helper()
	access := newFakeAccess()
	srv := newKeepaliveServer(t, access)
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL(srv), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	t.Cleanup(func() { _ = conn.Close() })
	readHello(t, conn)
	session := awaitSession(t, access)

	pings := make(chan struct{}, pingBuffer)
	conn.SetPingHandler(pongOrSilence(conn, tc, pings))
	go readUntilError(conn)

	if !tc.answers {
		awaitClosed(t, session)
		return
	}
	for range answersWant {
		awaitPing(t, pings)
	}
	requireOpen(t, session)
}

func pongOrSilence(
	conn *websocket.Conn,
	tc keepaliveCase,
	pings chan<- struct{},
) func(string) error {
	return func(data string) error {
		select {
		case pings <- struct{}{}:
		default:
		}
		if !tc.answers {
			return nil
		}
		return conn.WriteControl(websocket.PongMessage, []byte(data), time.Now().Add(waitLimit))
	}
}

func readUntilError(conn *websocket.Conn) {
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func requireOpen(
	t *testing.T,
	session *fakeSession,
) {
	t.Helper()
	select {
	case <-session.closed:
		require.FailNow(t, "a peer that answers pings was dropped")
	default:
	}
}

func awaitPing(
	t *testing.T,
	pings <-chan struct{},
) {
	t.Helper()
	select {
	case <-pings:
	case <-time.After(waitLimit):
		require.FailNow(t, "the daemon sent no ping")
	}
}

func newKeepaliveServer(
	t *testing.T,
	access *fakeAccess,
) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	browser.RegisterWithKeepalive(engine.Group("/v1"), access, pingInterval, pongDeadline)
	srv := httptest.NewServer(engine)
	t.Cleanup(srv.Close)
	return srv
}
