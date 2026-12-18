package diagnostic_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/diagnostic"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/fixture"
)

func TestDiagnosticsSnapshot_EmptyUntilEvent(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)
	assert.Empty(t, r.Diag.DiagnosticsSnapshot(fixture.Cwd))

	_, err := r.Requests.Completion(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, fixture.Pos())
	require.NoError(t, err)
	callback := fake.DiagCallback()
	require.NotNil(t, callback)
	callback(domlsp.DiagnosticsEvent{WsID: fixture.Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "boom"}}})

	snap := r.Diag.DiagnosticsSnapshot(fixture.Cwd)
	require.Len(t, snap, 1)
	assert.Equal(t, "boom", snap[0].Message)
	assert.Empty(t, r.Diag.DiagnosticsSnapshot("other"))
}

func TestOnDiagnostics_UserCallbackAlsoInvoked(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)
	var got domlsp.DiagnosticsEvent
	r.Diag.OnDiagnostics(func(event domlsp.DiagnosticsEvent) { got = event })

	_, err := r.Requests.Completion(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, fixture.Pos())
	require.NoError(t, err)
	callback := fake.DiagCallback()
	require.NotNil(t, callback)
	callback(domlsp.DiagnosticsEvent{WsID: fixture.Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "x"}}})

	assert.Equal(t, fixture.Cwd, got.WsID)
	require.Len(t, got.Diagnostics, 1)
}

func TestRecord_LaterEventReplacesTheSnapshot(t *testing.T) {
	d := diagnostic.New()

	d.Record(domlsp.DiagnosticsEvent{WsID: fixture.Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "a"}, {Message: "b"}}})
	d.Record(domlsp.DiagnosticsEvent{WsID: fixture.Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "c"}}})

	snap := d.DiagnosticsSnapshot(fixture.Cwd)
	require.Len(t, snap, 1)
	assert.Equal(t, "c", snap[0].Message)
}

func TestEvict_DropsOnlyThatSession(t *testing.T) {
	d := diagnostic.New()
	const other = "/threads/two"
	d.Record(domlsp.DiagnosticsEvent{WsID: fixture.Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "a"}}})
	d.Record(domlsp.DiagnosticsEvent{WsID: other, Diagnostics: []domlsp.Diagnostic{{Message: "b"}}})

	d.Evict(fixture.Cwd)

	assert.Empty(t, d.DiagnosticsSnapshot(fixture.Cwd))
	assert.Len(t, d.DiagnosticsSnapshot(other), 1)
}
