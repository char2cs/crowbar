package terminal_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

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
	rows   *memRows[terminal.StoreSession]
	home   string
	ticks  chan time.Time
	clock  *fakeClock
	start  time.Time
}

func newRigOn(
	tb testing.TB,
	home string,
	rows *memRows[terminal.StoreSession],
	limits terminal.Limits,
) *rig {
	tb.Helper()
	profiles := terminal.NewStoreProfiles(newMemRows(profileKey))
	themes := terminal.NewStoreThemes(newMemRows(themeKey))
	start := time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)
	clock := &fakeClock{now: start}
	ticks := make(chan time.Time)
	engine := terminal.New(profiles, profiles, themes, terminal.Options{
		Sessions: terminal.NewStoreSessions(rows, clock.Now),
		Home:     home,
		Clock:    clock.Now,
		Ticks:    ticks,
		Limits:   limits,
	})
	tb.Cleanup(engine.Shutdown)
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
) *terminal.StoreSession {
	t.Helper()
	row, err := r.rows.FindByKey(context.Background(), id)
	require.NoError(t, err)
	return row
}

func (r *rig) scrollbackPath(
	owner terminal.Owner,
	id string,
) string {
	dir := paths.SpaceTerminalsDir(r.home, owner.SpaceID)
	if owner.ThreadID != "" {
		dir = paths.TerminalDir(r.home, owner.ThreadID)
	}
	return filepath.Join(dir, id+".buf")
}

func (r *rig) hasScrollback(
	owner terminal.Owner,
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
	owner terminal.Owner,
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
	owner terminal.Owner,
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
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failed = errStoreDown
}

const leakRunEnv = "CRWB_TEST_RUN"

func TestMain(m *testing.M) {
	run := fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
	if err := os.Setenv(leakRunEnv, run); err != nil {
		fmt.Fprintln(os.Stderr, "leak check:", err)
		os.Exit(1)
	}
	code := m.Run()
	if code == 0 {
		code = checkNoSurvivors(leakRunEnv + "=" + run)
	}
	os.Exit(code)
}

func checkNoSurvivors(
	entry string,
) int {
	deadline := time.Now().Add(5 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		left, err := processesWithEnv(entry)
		if err != nil {
			fmt.Fprintln(os.Stderr, "leak check:", err)
			return 1
		}
		if len(left) == 0 {
			return 0
		}
		if time.Now().After(deadline) {
			fmt.Fprintf(os.Stderr, "leak check: processes outlived the tests: %v\n", left)
			return 1
		}
		<-ticker.C
	}
}

func processesWithEnv(
	entry string,
) (
	left []string,
	err error,
) {
	procs, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("read proc: %w", err)
	}
	self := strconv.Itoa(os.Getpid())
	for _, p := range procs {
		if p.Name() != self && hasEnv(p.Name(), entry) {
			left = append(left, p.Name())
		}
	}
	return left, nil
}

func hasEnv(
	pid string,
	entry string,
) bool {
	if _, err := strconv.Atoi(pid); err != nil {
		return false
	}
	env, err := os.ReadFile(filepath.Join("/proc", pid, "environ"))
	return err == nil && bytes.Contains(env, []byte(entry+"\x00"))
}
