package console_test

import (
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/console"
	"github.com/char2cs/crowbar/api/internal/core/logring"
	"github.com/char2cs/crowbar/api/internal/core/logring/stream"
)

const (
	logsPath      = "/console/logs"
	seededRecords = 2
	waitLimit     = 5 * time.Second
)

type fakeRing struct {
	stream *fakeStream
}

func (r *fakeRing) Wrap(next slog.Handler) slog.Handler {
	return next
}

func (r *fakeRing) Stream(
	_ uint64,
	_ slog.Level,
) stream.Stream {
	return stream.Stream{Backlog: r.stream, Follow: r.stream}
}

type fakeStream struct {
	live   chan stream.Record
	closed chan struct{}
	once   sync.Once
}

func newFakeStream() *fakeStream {
	return &fakeStream{live: make(chan stream.Record), closed: make(chan struct{})}
}

func (s *fakeStream) Replay() []stream.Record {
	return nil
}

func (s *fakeStream) Seq() uint64 {
	return 0
}

func (s *fakeStream) Reset() bool {
	return false
}

func (s *fakeStream) Live() <-chan stream.Record {
	return s.live
}

func (s *fakeStream) Close() {
	s.once.Do(func() {
		close(s.closed)
	})
}

func seededRing(
	t *testing.T,
	count int,
) (
	logs logring.Ring,
	log *slog.Logger,
) {
	t.Helper()

	logs = logring.New()
	log = slog.New(logs.Wrap(slog.NewTextHandler(&strings.Builder{}, &slog.HandlerOptions{Level: slog.LevelDebug})))
	for range count {
		log.Info("old", "component", "release", "k", "v")
	}
	return logs, log
}

func server(
	t *testing.T,
	logs logring.Ring,
) *httptest.Server {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	console.Register(r.Group("/"), logs)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func connect(
	t *testing.T,
	logs logring.Ring,
	query string,
) *websocket.Conn {
	t.Helper()

	srv := server(t, logs)
	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+logsPath+query, nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	t.Cleanup(func() {
		_ = conn.Close()
	})
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(waitLimit)))
	return conn
}

func nextFrame(
	t *testing.T,
	conn *websocket.Conn,
) (frame map[string]any) {
	t.Helper()

	require.NoError(t, conn.ReadJSON(&frame))
	return frame
}

func assertFrameHas(
	t *testing.T,
	got map[string]any,
	want map[string]any,
	label string,
) {
	t.Helper()

	for key, value := range want {
		assert.Equal(t, value, got[key], label+" "+key)
	}
}

func assertReplay(
	t *testing.T,
	query string,
	want []map[string]any,
) {
	t.Helper()

	ring, _ := seededRing(t, seededRecords)
	conn := connect(t, ring, query)
	for _, frame := range want {
		assertFrameHas(t, nextFrame(t, conn), frame, query)
	}
}

func TestSession_ReplaysThenSendsReadyThenFollowsLive(t *testing.T) {
	ring, log := seededRing(t, seededRecords)
	conn := connect(t, ring, "")

	first := nextFrame(t, conn)
	nextFrame(t, conn)
	ready := nextFrame(t, conn)
	log.Warn("fresh")
	live := nextFrame(t, conn)

	assert.Equal(t, map[string]any{"type": "log", "seq": float64(1), "time": first["time"], "level": "info", "component": "release", "msg": "old", "fields": map[string]any{"k": "v"}}, first)
	assert.Equal(t, map[string]any{"type": "ready", "seq": float64(2)}, ready)
	assert.Equal(t, "fresh", live["msg"])
	assert.InDelta(t, float64(3), live["seq"], 0)
}

func TestSession_ReplayHonoursSinceAndLevel(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  []map[string]any
	}{
		{
			name:  "since skips older records",
			query: "?since=1",
			want:  []map[string]any{{"type": "log", "seq": float64(2)}, {"type": "ready", "seq": float64(2)}},
		},
		{
			name:  "error level hides info",
			query: "?level=error",
			want:  []map[string]any{{"type": "ready", "seq": float64(2)}},
		},
		{
			name:  "level names are case-insensitive",
			query: "?level=WARN",
			want:  []map[string]any{{"type": "ready", "seq": float64(2)}},
		},
		{
			name:  "since newer than the daemon replays all and flags reset",
			query: "?since=50",
			want: []map[string]any{
				{"seq": float64(1)},
				{"seq": float64(2)},
				{"type": "ready", "seq": float64(2), "reset": true},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertReplay(t, tt.query, tt.want)
		})
	}
}

func TestSession_ClientHangsUpReleasesTheSubscription(t *testing.T) {
	feed := newFakeStream()
	conn := connect(t, &fakeRing{stream: feed}, "")
	require.Equal(t, "ready", nextFrame(t, conn)["type"])

	require.NoError(t, conn.Close())

	select {
	case <-feed.closed:
	case <-time.After(waitLimit):
		t.Fatal("the subscription was not released")
	}
}

func TestSession_SubscriptionEndsOnItsOwnDisconnectsTheClient(t *testing.T) {
	feed := newFakeStream()
	conn := connect(t, &fakeRing{stream: feed}, "")
	require.Equal(t, "ready", nextFrame(t, conn)["type"])
	close(feed.live)

	_, _, err := conn.ReadMessage()

	require.Error(t, err)
	select {
	case <-feed.closed:
	case <-time.After(waitLimit):
		t.Fatal("the subscription was not released")
	}
}
