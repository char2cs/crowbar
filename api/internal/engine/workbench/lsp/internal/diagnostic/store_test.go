package diagnostic_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/diagnostic"
)

func TestDiagnosticsSnapshot_EmptyUntilEvent(t *testing.T) {
	fake := NewServer(NullResult)
	r := NewRig(fake)
	assert.Empty(t, r.Diag.DiagnosticsSnapshot(Cwd))

	_, err := r.Requests.Completion(context.Background(), Cwd, Tree, GoFile, Pos())
	require.NoError(t, err)
	callback := fake.DiagCallback()
	require.NotNil(t, callback)
	callback(domlsp.DiagnosticsEvent{WsID: Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "boom"}}})

	snap := r.Diag.DiagnosticsSnapshot(Cwd)
	require.Len(t, snap, 1)
	assert.Equal(t, "boom", snap[0].Message)
	assert.Empty(t, r.Diag.DiagnosticsSnapshot("other"))
}

func TestOnDiagnostics_UserCallbackAlsoInvoked(t *testing.T) {
	fake := NewServer(NullResult)
	r := NewRig(fake)
	var got domlsp.DiagnosticsEvent
	r.Diag.OnDiagnostics(func(event domlsp.DiagnosticsEvent) { got = event })

	_, err := r.Requests.Completion(context.Background(), Cwd, Tree, GoFile, Pos())
	require.NoError(t, err)
	callback := fake.DiagCallback()
	require.NotNil(t, callback)
	callback(domlsp.DiagnosticsEvent{WsID: Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "x"}}})

	assert.Equal(t, Cwd, got.WsID)
	require.Len(t, got.Diagnostics, 1)
}

func TestRecord_LaterEventReplacesTheSnapshot(t *testing.T) {
	d := diagnostic.New()

	d.Record(domlsp.DiagnosticsEvent{WsID: Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "a"}, {Message: "b"}}})
	d.Record(domlsp.DiagnosticsEvent{WsID: Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "c"}}})

	snap := d.DiagnosticsSnapshot(Cwd)
	require.Len(t, snap, 1)
	assert.Equal(t, "c", snap[0].Message)
}

func TestEvict_DropsOnlyThatSession(t *testing.T) {
	d := diagnostic.New()
	const other = "/threads/two"
	d.Record(domlsp.DiagnosticsEvent{WsID: Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "a"}}})
	d.Record(domlsp.DiagnosticsEvent{WsID: other, Diagnostics: []domlsp.Diagnostic{{Message: "b"}}})

	d.Evict(Cwd)

	assert.Empty(t, d.DiagnosticsSnapshot(Cwd))
	assert.Len(t, d.DiagnosticsSnapshot(other), 1)
}
