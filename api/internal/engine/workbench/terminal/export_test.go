package terminal_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

const (
	awaitTimeout   = 20 * time.Second
	frameBacklog   = 1024
	spaceFixtureID = "space-1"
	pollInterval   = 10 * time.Millisecond
)

type receivedFrame struct {
	kind int
	data []byte
}

type fakeConn struct {
	frames chan receivedFrame
	inbox  chan []byte
	closed chan struct{}
	once   sync.Once
}

func newFakeConn() *fakeConn {
	return &fakeConn{
		frames: make(chan receivedFrame, frameBacklog),
		inbox:  make(chan []byte, frameBacklog),
		closed: make(chan struct{}),
	}
}

func (c *fakeConn) WriteMessage(
	messageType int,
	data []byte,
) error {
	select {
	case c.frames <- receivedFrame{kind: messageType, data: append([]byte(nil), data...)}:
		return nil
	case <-c.closed:
		return os.ErrClosed
	}
}

func (c *fakeConn) SetWriteDeadline(
	_ time.Time,
) error {
	return nil
}

func (c *fakeConn) Close() error {
	c.once.Do(func() { close(c.closed) })
	return nil
}

func (c *fakeConn) ReadMessage() (
	messageType int,
	payload []byte,
	err error,
) {
	select {
	case payload = <-c.inbox:
		return websocket.TextMessage, payload, nil
	case <-c.closed:
		return 0, nil, os.ErrClosed
	}
}

func (c *fakeConn) send(
	t *testing.T,
	message map[string]any,
) {
	t.Helper()
	encoded, err := json.Marshal(message)
	require.NoError(t, err)
	c.inbox <- encoded
}

func (c *fakeConn) nextFrame(
	t *testing.T,
	deadline <-chan time.Time,
) receivedFrame {
	t.Helper()
	select {
	case frame := <-c.frames:
		return frame
	case <-deadline:
		require.FailNow(t, "timed out waiting for a terminal frame")
	}
	return receivedFrame{}
}

func (c *fakeConn) awaitFrame(
	t *testing.T,
	match func(frame receivedFrame) bool,
) receivedFrame {
	t.Helper()
	deadline := time.After(awaitTimeout)
	for {
		frame := c.nextFrame(t, deadline)
		if match(frame) {
			return frame
		}
	}
}

func (c *fakeConn) awaitOutput(
	t *testing.T,
	want string,
) {
	t.Helper()
	var seen strings.Builder
	deadline := time.After(awaitTimeout)
	for !strings.Contains(seen.String(), want) {
		seen.Write(c.nextFrame(t, deadline).data)
	}
}

func (c *fakeConn) sendAll(
	t *testing.T,
	messages []map[string]any,
) {
	t.Helper()
	for _, message := range messages {
		c.send(t, message)
	}
}

func newEngine(
	tb testing.TB,
) *terminal.Engine {
	tb.Helper()
	profiles := terminal.NewStoreProfiles(newMemRows(profileKey))
	themes := terminal.NewStoreThemes(newMemRows(themeKey))
	engine := terminal.New(profiles, profiles, themes)
	tb.Cleanup(engine.Shutdown)
	return engine
}

type exitReport struct {
	code   int
	screen string
}

func exitCollector(
	reports chan<- exitReport,
) func(code int, screen string) {
	return func(
		code int,
		screen string,
	) {
		reports <- exitReport{code: code, screen: screen}
	}
}

func runCommand(
	t *testing.T,
	engine *terminal.Engine,
	script string,
) exitReport {
	t.Helper()
	reports := make(chan exitReport, 1)
	_, err := engine.CreateCommand(
		context.Background(),
		spaceFixtureID,
		t.TempDir(),
		[]string{"/bin/sh", "-c", script},
		os.Environ(),
		exitCollector(reports),
	)
	require.NoError(t, err)
	select {
	case report := <-reports:
		return report
	case <-time.After(awaitTimeout):
		require.FailNow(t, "command did not exit")
	}
	return exitReport{}
}

var errStoreDown = errors.New("store down")

type memRows[T any] struct {
	mu     sync.Mutex
	keyOf  func(T) string
	rows   map[string]T
	failed error
}

func newMemRows[T any](
	keyOf func(T) string,
) *memRows[T] {
	return &memRows[T]{keyOf: keyOf, rows: map[string]T{}}
}

func (m *memRows[T]) FindByKey(
	_ context.Context,
	id string,
) (
	*T,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failed != nil {
		return nil, m.failed
	}
	row, ok := m.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (m *memRows[T]) FindAll(
	_ context.Context,
) (
	all []T,
	err error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failed != nil {
		return nil, m.failed
	}
	return slices.Collect(maps.Values(m.rows)), nil
}

func (m *memRows[T]) Save(
	_ context.Context,
	item T,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failed != nil {
		return m.failed
	}
	m.rows[m.keyOf(item)] = item
	return nil
}

func (m *memRows[T]) Delete(
	_ context.Context,
	id string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failed != nil {
		return m.failed
	}
	delete(m.rows, id)
	return nil
}

func (m *memRows[T]) Atomically(
	_ context.Context,
	fn func(tx terminal.StoreTx[T]) error,
) error {
	return fn(m)
}

func (m *memRows[T]) fail() {
	m.failed = errStoreDown
}
