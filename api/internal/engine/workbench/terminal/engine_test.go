package terminal_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
	storerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store"
	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/profile"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
	themerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/theme"
	"github.com/char2cs/crowbar/api/internal/testutil/process"
)

func TestNew_StartsEmpty(t *testing.T) {
	engine := newEngine(t)

	assert.Empty(t, engine.ListSessions())
	assert.False(t, engine.SessionExists(context.Background(), "missing"))
	assert.False(t, engine.SessionLive(context.Background(), "missing"))
}

func TestEngine_CreateIndexesSessionsByOwner(t *testing.T) {
	tests := []struct {
		name         string
		owner        domainterminal.Owner
		inThreadList bool
		inSpaceList  bool
		inRowList    bool
	}{
		{
			name:         "thread session",
			owner:        domainterminal.Owner{SpaceID: "space-1", ThreadID: "thread-1"},
			inThreadList: true,
		},
		{
			name:        "space session",
			owner:       domainterminal.Owner{SpaceID: "space-1"},
			inSpaceList: true,
		},
		{
			name:      "a row's own session is listed for the row only",
			owner:     domainterminal.Owner{SpaceID: "space-1", FolderID: "row-1"},
			inRowList: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)

			id, err := engine.Create(context.Background(), tt.owner, t.TempDir(), "")
			require.NoError(t, err)

			assert.Equal(t, []string{id}, engine.ListSessions())
			assert.Equal(t, tt.inThreadList, len(engine.ListSessionsOf("thread-1")) == 1)
			assert.Equal(t, tt.inSpaceList, len(engine.ListSessionsOf("space-1")) == 1)
			assert.Equal(t, tt.inRowList, len(engine.ListSessionsOf("row-1")) == 1)
			state, ok := engine.StateOf(id)
			assert.True(t, ok)
			assert.Equal(t, "detached", state)
		})
	}
}

func TestEngine_CreateRejectsUnknownProfile(t *testing.T) {
	engine := newEngine(t)

	_, err := engine.Create(context.Background(), domainterminal.Owner{SpaceID: "space-1"}, t.TempDir(), "missing")

	require.ErrorIs(t, err, terminal.ErrProfileNotFound)
	assert.Empty(t, engine.ListSessions())
}

func TestEngine_CreateRunsProfileStartupCommands(t *testing.T) {
	engine := newEngine(t)
	profile, err := engine.CreateProfile(context.Background(), terminal.Profile{
		Name:            "greeter",
		Shell:           "/bin/sh",
		StartupCommands: []string{"echo startup-$((20+22))"},
	})
	require.NoError(t, err)
	id, err := engine.Create(context.Background(), domainterminal.Owner{SpaceID: "space-1"}, t.TempDir(), profile.ID)
	require.NoError(t, err)
	conn := newFakeConn()
	attached := make(chan error, 1)

	go func() { attached <- engine.Attach(context.Background(), id, conn, conn) }()
	conn.awaitOutput(t, "startup-42")

	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
}

func TestMain(m *testing.M) {
	process.RunWithoutLeaks(m)
}

const (
	awaitTimeout    = 20 * time.Second
	frameBacklog    = 1024
	spaceFixtureID  = "space-1"
	pollInterval    = 10 * time.Millisecond
	shellPrompt     = "<<CRWB-RDY>>"
	foregroundToken = "FG-ON"
	foregroundLine  = "( printf '%s\\n' FG-ON; exec sleep 9999 )\n"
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

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(time.Nanosecond)
	return c.now
}

func (c *fakeClock) advance(
	d time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type rig struct {
	engine *terminal.Engine
	rows   *memRows[sessionrow.Row]
	home   string
	ticks  chan time.Time
	clock  *fakeClock
	start  time.Time
}

func newRigOn(
	tb testing.TB,
	home string,
	rows *memRows[sessionrow.Row],
	limits terminal.Limits,
) *rig {
	tb.Helper()
	profiles := profilerow.NewStore(newMemRows(profileKey))
	themes := themerow.NewStore(newMemRows(themeKey))
	start := time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)
	clock := &fakeClock{now: start}
	ticks := make(chan time.Time)
	engine := terminal.New(profiles, themes, terminal.Options{
		Sessions: sessionrow.NewStore(rows, clock.Now),
		Home:     home,
		Clock:    clock.Now,
		Ticks:    ticks,
		Limits:   limits,
	})
	tb.Cleanup(func() { engine.Shutdown(context.Background()) })
	return &rig{engine: engine, rows: rows, home: home, ticks: ticks, clock: clock, start: start}
}

func newRigLimited(
	tb testing.TB,
	limits terminal.Limits,
) *rig {
	tb.Helper()
	return newRigOn(tb, tb.TempDir(), newMemRows(sessionKey), limits)
}

func newRig(
	tb testing.TB,
) *rig {
	tb.Helper()
	return newRigLimited(tb, terminal.DefaultLimits())
}

func newEngine(
	tb testing.TB,
) *terminal.Engine {
	tb.Helper()
	return newRig(tb).engine
}

func (r *rig) maintain() {
	r.ticks <- r.clock.Now()
	r.ticks <- r.clock.Now()
}

func (r *rig) row(
	t *testing.T,
	id string,
) *sessionrow.Row {
	t.Helper()
	row, err := r.rows.FindByKey(context.Background(), id)
	require.NoError(t, err)
	return row
}

func (r *rig) scrollbackPath(
	owner domainterminal.Owner,
	id string,
) string {
	dir := paths.SpaceTerminalsDir(r.home, owner.SpaceID)
	if owner.ThreadID != "" {
		dir = paths.TerminalDir(r.home, owner.ThreadID)
	}
	return filepath.Join(dir, id+".buf")
}

func (r *rig) hasScrollback(
	owner domainterminal.Owner,
	id string,
) bool {
	_, err := os.Stat(r.scrollbackPath(owner, id))
	return err == nil
}

func pinShell(
	t *testing.T,
) {
	t.Helper()
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("PS1", shellPrompt)
	t.Setenv("ENV", "")
	t.Setenv("BASH_ENV", "")
}

func screenOf(
	engine *terminal.Engine,
	id string,
) string {
	state, err := engine.ScreenState(id)
	if err != nil {
		return ""
	}
	return state.Text
}

func awaitScreen(
	t *testing.T,
	engine *terminal.Engine,
	id string,
	want string,
) {
	t.Helper()
	require.Eventually(t, func() bool {
		return strings.Contains(screenOf(engine, id), want)
	}, awaitTimeout, pollInterval)
}

func readyShell(
	t *testing.T,
	r *rig,
	owner domainterminal.Owner,
	cwd string,
) string {
	t.Helper()
	pinShell(t)
	id, err := r.engine.Create(context.Background(), owner, cwd, "")
	require.NoError(t, err)
	awaitScreen(t, r.engine, id, shellPrompt)
	return id
}

func runningShell(
	t *testing.T,
	r *rig,
	owner domainterminal.Owner,
) string {
	t.Helper()
	id := readyShell(t, r, owner, t.TempDir())
	require.NoError(t, r.engine.Write(context.Background(), id, []byte(foregroundLine)))
	awaitScreen(t, r.engine, id, foregroundToken)
	return id
}

func touch(
	t *testing.T,
	r *rig,
	id string,
) {
	t.Helper()
	r.clock.advance(time.Minute)
	conn := newFakeConn()
	attached := make(chan error, 1)
	go func() { attached <- r.engine.Attach(context.Background(), id, conn, conn) }()
	conn.awaitOutput(t, shellPrompt)
	require.NoError(t, conn.Close())
	require.NoError(t, <-attached)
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
		domainterminal.Owner{SpaceID: spaceFixtureID},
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
	saving func()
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
	if m.saving != nil {
		m.saving()
	}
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
	fn func(tx storerow.Tx[T]) error,
) error {
	return fn(m)
}

func (m *memRows[T]) Native() any {
	return nil
}

func (m *memRows[T]) fail() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failed = errStoreDown
}

func profileKey(
	p profilerow.Row,
) string {
	return p.ID
}

func themeKey(
	t themerow.Row,
) string {
	return t.ID
}

func sessionKey(
	s sessionrow.Row,
) string {
	return s.ID
}
