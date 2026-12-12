package lsp

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

const (
	otherCwd    = "/threads/two"
	unknownFile = "/tree/notes.unknownext"
)

type fakeEmitter struct {
	mu      sync.Mutex
	signals []event.Signal
}

func (f *fakeEmitter) Signal(
	sig event.Signal,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.signals = append(f.signals, sig)
}

func (f *fakeEmitter) emitted() []event.Signal {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]event.Signal(nil), f.signals...)
}

func newTestEngine(
	fake *fakeServer,
	emitter Emitter,
) *host[*fakeServer] {
	reg := registry.New(nil)
	spawn := func(
		_ context.Context,
		_ registry.ServerSpec,
		_ string,
	) (
		srv *fakeServer,
		err error,
	) {
		return fake, nil
	}
	return newHost(emitter, reg, manager.New(reg, spawn, manager.WithLookPath(foundOnPath)))
}

func openGoFile(
	t *testing.T,
	e *host[*fakeServer],
) {
	t.Helper()
	require.NoError(t, e.DidOpen(context.Background(), cwd, tree, goFile, "go", "package main"))
}

func leaveClosed(
	_ *testing.T,
	_ *host[*fakeServer],
) {
}

func TestNew_BuildsAnEngine(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]registry.ServerSpec
	}{
		{"defaults", nil},
		{"overrides", map[string]registry.ServerSpec{
			".go": {Command: "gopls-x", LanguageID: "go", Extensions: []string{".go"}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, New(&fakeEmitter{}, tt.overrides))
		})
	}
}

func TestSpawnProcess_BadCommandErrors(t *testing.T) {
	_, err := spawnProcess(
		context.Background(),
		registry.ServerSpec{Command: "crowbar-no-such-lsp-binary-xyz"},
		t.TempDir(),
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "lsp: spawn")
}

func TestDiagnostics_EmitSignalsKeyedByCwdAndKeepLatestSnapshot(t *testing.T) {
	fake := newFakeServer(nullResult)
	emitter := &fakeEmitter{}
	e := newTestEngine(fake, emitter)
	openGoFile(t, e)
	publish := fake.diagCallback()
	require.NotNil(t, publish)

	publish(domlsp.DiagnosticsEvent{WsID: cwd, Diagnostics: []domlsp.Diagnostic{{Message: "boom"}}})
	publish(domlsp.DiagnosticsEvent{WsID: cwd, Diagnostics: []domlsp.Diagnostic{{Message: "again"}}})

	assert.Equal(t, []event.Signal{
		{Name: event.Name(event.SignalDiagnostics), Target: cwd, Revision: 1},
		{Name: event.Name(event.SignalDiagnostics), Target: cwd, Revision: 2},
	}, emitter.emitted())
	snapshot := e.Diagnostics(cwd)
	require.Len(t, snapshot, 1)
	assert.Equal(t, "again", snapshot[0].Message)
	assert.Empty(t, e.Diagnostics("ghost"))
	assert.Equal(t, snapshot, e.DiagnosticsSnapshot(cwd))
	assert.Empty(t, e.DiagnosticsSnapshot("ghost"))
}

func TestStatus_ReflectsTheServer(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		prepare  func(t *testing.T, e *host[*fakeServer])
		want     domlsp.ServerState
	}{
		{"unsupported file", unknownFile, leaveClosed, domlsp.ServerUnsupported},
		{"installed but not started", goFile, leaveClosed, domlsp.ServerStopped},
		{"running", goFile, openGoFile, domlsp.ServerRunning},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEngine(newFakeServer(nullResult), &fakeEmitter{})
			tt.prepare(t, e)

			assert.Equal(t, tt.want, e.Status(cwd, tt.filePath).State)
		})
	}
}

func TestRestart(t *testing.T) {
	tests := []struct {
		name       string
		filePath   string
		prepare    func(t *testing.T, e *host[*fakeServer])
		replayErr  error
		wantReplay int
		wantErr    bool
	}{
		{"no server for the file", unknownFile, leaveClosed, nil, 0, false},
		{"server not running", goFile, leaveClosed, nil, 0, false},
		{"running server replays", goFile, openGoFile, nil, 1, false},
		{"replay failure surfaces", goFile, openGoFile, errors.New("replay failed"), 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeServer(nullResult)
			fake.replayErr = tt.replayErr
			e := newTestEngine(fake, &fakeEmitter{})
			tt.prepare(t, e)

			_, err := e.Restart(context.Background(), cwd, tt.filePath)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.wantReplay, fake.replayCount())
		})
	}
}
