package lsp

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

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
	return newHost(emitter, reg, manager.New(reg, spawn, foundOnPath))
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
		{Name: event.Name(wire.SignalDiagnostics), Target: cwd, Revision: 1},
		{Name: event.Name(wire.SignalDiagnostics), Target: cwd, Revision: 2},
	}, emitter.emitted())
	snapshot := e.DiagnosticsSnapshot(cwd)
	require.Len(t, snapshot, 1)
	assert.Equal(t, "again", snapshot[0].Message)
	assert.Empty(t, e.DiagnosticsSnapshot("ghost"))
}
