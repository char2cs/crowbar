package keepalive_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"errors"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/keepalive"
)

const (
	pingsExpected = 20
	shortPing     = time.Millisecond
	shortPong     = 200 * time.Millisecond
	controlWindow = time.Second
)

type fakePinger struct {
	pings chan struct{}
	err   error
}

func (f *fakePinger) WriteControl(
	_ int,
	_ []byte,
	_ time.Time,
) error {
	if f.err != nil {
		return f.err
	}
	f.pings <- struct{}{}
	return nil
}

var errPeerGone = errors.New("peer gone")

func TestDefaultKeepAlive_IsThirtySecondPingsAndSixtySecondPongs(t *testing.T) {
	keep := keepalive.DefaultKeepalive()

	assert.Equal(t, 30*time.Second, keep.Ping)
	assert.Equal(t, 60*time.Second, keep.Pong)
	assert.Equal(t, 10*time.Second, keep.Write)
}

func TestKeepAlive_PingsUntilDone(t *testing.T) {
	keep := keepalive.Keepalive{Ping: shortPing, Pong: shortPong, Write: controlWindow}
	pinger := &fakePinger{pings: make(chan struct{}, 1)}
	done := make(chan struct{})

	stopped := keep.Pings(pinger, done)
	for range pingsExpected {
		<-pinger.pings
	}
	close(done)

	<-stopped
}

func TestKeepAlive_StopsWhenAPingCannotBeWritten(t *testing.T) {
	keep := keepalive.Keepalive{Ping: shortPing, Pong: shortPong, Write: controlWindow}
	pinger := &fakePinger{err: errPeerGone}

	stopped := keep.Pings(pinger, make(chan struct{}))

	<-stopped
}

func keepaliveServer(
	keep keepalive.Keepalive,
	readEnded chan<- struct{},
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		if keep.Arm(conn) != nil {
			return
		}
		done := make(chan struct{})
		stopped := keep.Pings(conn, done)
		defer func() {
			close(done)
			<-stopped
		}()
		readUntilError(conn)
		close(readEnded)
	}
}

func readUntilError(
	conn *websocket.Conn,
) {
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func keptAlive(
	t *testing.T,
	keep keepalive.Keepalive,
) (
	conn *websocket.Conn,
	readEnded <-chan struct{},
) {
	t.Helper()
	ended := make(chan struct{})
	srv := httptest.NewServer(keepaliveServer(keep, ended))
	t.Cleanup(srv.Close)
	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	t.Cleanup(func() { _ = conn.Close() })
	return conn, ended
}

func TestKeepAlive_APeerThatPongsStaysAndIsPinged(t *testing.T) {
	conn, readEnded := keptAlive(t, keepalive.Keepalive{Ping: shortPing, Pong: shortPong, Write: controlWindow})
	pings := make(chan struct{}, 64)
	conn.SetPingHandler(func(data string) error {
		pings <- struct{}{}
		return conn.WriteControl(websocket.PongMessage, []byte(data), time.Now().Add(controlWindow))
	})
	go readUntilError(conn)

	for range 3 * pingsExpected {
		select {
		case <-pings:
		case <-readEnded:
			require.FailNow(t, "a peer that pongs was cut")
		}
	}
}

func TestKeepAlive_APeerThatNeverPongsIsCut(t *testing.T) {
	conn, readEnded := keptAlive(t, keepalive.Keepalive{Ping: shortPing, Pong: shortPong, Write: controlWindow})
	conn.SetPingHandler(func(string) error { return nil })
	go readUntilError(conn)

	<-readEnded
}
