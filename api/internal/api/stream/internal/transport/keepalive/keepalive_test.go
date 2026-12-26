package keepalive_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/keepalive"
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

func TestDefaultKeepAlive_WritesWithinTenSeconds(t *testing.T) {
	keep := keepalive.Default()

	assert.Equal(t, 10*time.Second, keep.WriteTimeout())
}

type deadlineConn struct {
	net.Conn
	mu       sync.Mutex
	deadline time.Time
}

func (d *deadlineConn) SetReadDeadline(
	at time.Time,
) error {
	d.mu.Lock()
	d.deadline = at
	d.mu.Unlock()
	return d.Conn.SetReadDeadline(at)
}

func (d *deadlineConn) armedDeadline() (at time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.deadline
}

func closingUpgrade(
	w http.ResponseWriter,
	r *http.Request,
) {
	conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
	if err == nil {
		_ = conn.Close()
	}
}

func TestDefaultKeepAlive_ArmsAMinuteToReadAPong(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(closingUpgrade))
	t.Cleanup(srv.Close)
	var tracked *deadlineConn
	dialer := websocket.Dialer{NetDialContext: func(
		ctx context.Context,
		network string,
		addr string,
	) (
		net.Conn,
		error,
	) {
		raw, err := (&net.Dialer{}).DialContext(ctx, network, addr)
		tracked = &deadlineConn{Conn: raw}
		return tracked, err
	}}
	conn, resp, err := dialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	t.Cleanup(func() { _ = conn.Close() })
	before := time.Now()

	require.NoError(t, keepalive.Default().Arm(conn))

	window := tracked.armedDeadline().Sub(before)
	assert.InDelta(t, time.Minute.Seconds(), window.Seconds(), 5)
}

func TestKeepAlive_PingsUntilDone(t *testing.T) {
	keep := keepalive.New(shortPing, shortPong, controlWindow)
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
	keep := keepalive.New(shortPing, shortPong, controlWindow)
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
	conn, readEnded := keptAlive(t, keepalive.New(shortPing, shortPong, controlWindow))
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
	conn, readEnded := keptAlive(t, keepalive.New(shortPing, shortPong, controlWindow))
	conn.SetPingHandler(func(string) error { return nil })
	go readUntilError(conn)

	<-readEnded
}
