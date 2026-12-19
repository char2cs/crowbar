package manager

import (
	"context"
	"os/exec"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

type fakeServer struct {
	mu       sync.Mutex
	closed   int
	diagFn   func(domlsp.DiagnosticsEvent)
	exitFn   func()
	initRoot string
	initErr  error
}

func (f *fakeServer) OnDiagnostics(
	fn func(domlsp.DiagnosticsEvent),
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.diagFn = fn
}

func (f *fakeServer) OnExit(
	fn func(),
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.exitFn = fn
}

func (f *fakeServer) Initialize(
	_ context.Context,
	rootDir string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.initRoot = rootDir
	return f.initErr
}

func (f *fakeServer) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed++
	return nil
}

func (f *fakeServer) closeCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}

func (f *fakeServer) hasDiagnosticsHook() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.diagFn != nil
}

func (f *fakeServer) emit(
	event domlsp.DiagnosticsEvent,
) {
	f.mu.Lock()
	fn := f.diagFn
	f.mu.Unlock()
	fn(event)
}

func (f *fakeServer) exit() {
	f.mu.Lock()
	fn := f.exitFn
	f.mu.Unlock()
	fn()
}

type harness struct {
	mu       sync.Mutex
	spawned  []*fakeServer
	spawnErr error
	initErr  error
}

func (h *harness) spawn(
	_ context.Context,
	_ registry.ServerSpec,
	_ string,
) (
	srv *fakeServer,
	err error,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.spawnErr != nil {
		return nil, h.spawnErr
	}
	srv = &fakeServer{initErr: h.initErr}
	h.spawned = append(h.spawned, srv)
	return srv, nil
}

func (h *harness) servers() []*fakeServer {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]*fakeServer(nil), h.spawned...)
}

func foundLookPath(
	command string,
) (
	path string,
	err error,
) {
	return "/usr/bin/" + command, nil
}

func missingLookPath(
	_ string,
) (
	path string,
	err error,
) {
	return "", exec.ErrNotFound
}

type switchableLookPath struct {
	installed bool
}

func (s *switchableLookPath) find(
	command string,
) (
	path string,
	err error,
) {
	if !s.installed {
		return missingLookPath(command)
	}
	return foundLookPath(command)
}

func newTestManager(
	h *harness,
) *Manager[*fakeServer] {
	return New(registry.New(nil), h.spawn, foundLookPath)
}

type diagnosticsLog struct {
	mu     sync.Mutex
	events []domlsp.DiagnosticsEvent
}

func (d *diagnosticsLog) record(
	event domlsp.DiagnosticsEvent,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.events = append(d.events, event)
}

func (d *diagnosticsLog) all() []domlsp.DiagnosticsEvent {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]domlsp.DiagnosticsEvent(nil), d.events...)
}

func TestManager_OnDiagnosticsStampsTheSessionKeyAndRelativisesPaths(
	t *testing.T,
) {
	tests := []struct {
		name         string
		cwd          string
		worktreePath string
		emitted      string
		wantPath     string
	}{
		{"inside the worktree", "/repo", "/repo", "/repo/pkg/util.go", "pkg/util.go"},
		{"outside the worktree", "/repo", "/repo", "/usr/local/go/src/fmt/print.go", "/usr/local/go/src/fmt/print.go"},
		{"key differs from worktree", "/chat", "/chat/wt", "/chat/wt/main.go", "main.go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &harness{}
			m := newTestManager(h)
			var log diagnosticsLog
			m.OnDiagnostics(log.record)

			_, err := m.ServerForFile(context.Background(), tt.cwd, tt.worktreePath, "main.go")
			require.NoError(t, err)
			h.servers()[0].emit(domlsp.DiagnosticsEvent{
				Diagnostics: []domlsp.Diagnostic{{FilePath: tt.emitted, Message: "boom"}},
			})

			got := log.all()
			require.Len(t, got, 1)
			assert.Equal(t, tt.cwd, got[0].WsID)
			require.Len(t, got[0].Diagnostics, 1)
			assert.Equal(t, tt.wantPath, got[0].Diagnostics[0].FilePath)
		})
	}
}

func TestManager_OnDiagnosticsFansInEveryServer(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)
	var log diagnosticsLog
	m.OnDiagnostics(log.record)
	ctx := context.Background()

	_, err := m.ServerForFile(ctx, "a", "/a", "main.go")
	require.NoError(t, err)
	_, err = m.ServerForFile(ctx, "b", "/b", "app.ts")
	require.NoError(t, err)
	for _, srv := range h.servers() {
		srv.emit(domlsp.DiagnosticsEvent{Diagnostics: []domlsp.Diagnostic{{Message: "m"}}})
	}

	byKey := map[string]int{}
	for _, event := range log.all() {
		byKey[event.WsID]++
	}
	assert.Equal(t, map[string]int{"a": 1, "b": 1}, byKey)
}

func TestManager_WithoutOnDiagnosticsServersAreNotWired(
	t *testing.T,
) {
	h := &harness{}
	m := newTestManager(h)

	_, err := m.ServerForFile(context.Background(), "a", "/a", "main.go")
	require.NoError(t, err)

	assert.False(t, h.servers()[0].hasDiagnosticsHook())
}

func TestStatus_DependsOnWhetherTheBinaryIsInstalled(
	t *testing.T,
) {
	tests := []struct {
		name     string
		lookPath launch.LookPath
		want     domlsp.ServerState
	}{
		{"found", foundLookPath, domlsp.ServerStopped},
		{"missing", missingLookPath, domlsp.ServerNotInstalled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(registry.New(nil), (&harness{}).spawn, tt.lookPath)

			assert.Equal(t, tt.want, m.Status("a", "main.go").State)
		})
	}
}
