package host_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/diagnostic"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

func newTestEngine(
	fake *fixture.Server,
	emitter diagnostic.Emitter,
) *host.Host[*fixture.Server] {
	reg := registry.New(nil)
	spawn := func(
		_ context.Context,
		_ registry.ServerSpec,
		_ string,
	) (
		srv *fixture.Server,
		err error,
	) {
		return fake, nil
	}
	return host.New(emitter, reg, manager.New(reg, spawn, fixture.FoundOnPath))
}

func openGoFile(
	t *testing.T,
	e *host.Host[*fixture.Server],
) {
	t.Helper()
	require.NoError(t, e.DidOpen(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "package main"))
}

func leaveClosed(
	_ *testing.T,
	_ *host.Host[*fixture.Server],
) {
}

func TestDiagnostics_EmitSignalsKeyedByCwdAndKeepLatestSnapshot(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	emitter := &fixture.Emitter{}
	e := newTestEngine(fake, emitter)
	openGoFile(t, e)
	publish := fake.DiagCallback()
	require.NotNil(t, publish)

	publish(domlsp.DiagnosticsEvent{WsID: fixture.Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "boom"}}})
	publish(domlsp.DiagnosticsEvent{WsID: fixture.Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "again"}}})

	assert.Equal(t, []event.Signal{
		{Name: event.Name(wire.SignalDiagnostics), Target: fixture.Cwd, Revision: 1},
		{Name: event.Name(wire.SignalDiagnostics), Target: fixture.Cwd, Revision: 2},
	}, emitter.Emitted())
	snapshot := e.DiagnosticsSnapshot(fixture.Cwd)
	require.Len(t, snapshot, 1)
	assert.Equal(t, "again", snapshot[0].Message)
	assert.Empty(t, e.DiagnosticsSnapshot("ghost"))
}
