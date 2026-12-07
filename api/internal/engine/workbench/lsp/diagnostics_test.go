package lsp

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func TestDiagnosticsSnapshot_EmptyUntilEvent(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)
	assert.Empty(t, r.diag.DiagnosticsSnapshot(cwd))

	_, err := r.requests.Completion(context.Background(), cwd, tree, goFile, pos())
	require.NoError(t, err)
	callback := fake.diagCallback()
	require.NotNil(t, callback)
	callback(domlsp.DiagnosticsEvent{WsID: cwd, Diagnostics: []domlsp.Diagnostic{{Message: "boom"}}})

	snap := r.diag.DiagnosticsSnapshot(cwd)
	require.Len(t, snap, 1)
	assert.Equal(t, "boom", snap[0].Message)
	assert.Empty(t, r.diag.DiagnosticsSnapshot("other"))
}

func TestOnDiagnostics_UserCallbackAlsoInvoked(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)
	var got domlsp.DiagnosticsEvent
	r.diag.OnDiagnostics(func(event domlsp.DiagnosticsEvent) { got = event })

	_, err := r.requests.Completion(context.Background(), cwd, tree, goFile, pos())
	require.NoError(t, err)
	callback := fake.diagCallback()
	require.NotNil(t, callback)
	callback(domlsp.DiagnosticsEvent{WsID: cwd, Diagnostics: []domlsp.Diagnostic{{Message: "x"}}})

	assert.Equal(t, cwd, got.WsID)
	require.Len(t, got.Diagnostics, 1)
}

func TestRecord_LaterEventReplacesTheSnapshot(t *testing.T) {
	d := newDiagnostics()

	d.record(domlsp.DiagnosticsEvent{WsID: cwd, Diagnostics: []domlsp.Diagnostic{{Message: "a"}, {Message: "b"}}})
	d.record(domlsp.DiagnosticsEvent{WsID: cwd, Diagnostics: []domlsp.Diagnostic{{Message: "c"}}})

	snap := d.DiagnosticsSnapshot(cwd)
	require.Len(t, snap, 1)
	assert.Equal(t, "c", snap[0].Message)
}

func TestEvict_DropsOnlyThatSession(t *testing.T) {
	d := newDiagnostics()
	const other = "/threads/two"
	d.record(domlsp.DiagnosticsEvent{WsID: cwd, Diagnostics: []domlsp.Diagnostic{{Message: "a"}}})
	d.record(domlsp.DiagnosticsEvent{WsID: other, Diagnostics: []domlsp.Diagnostic{{Message: "b"}}})

	d.evict(cwd)

	assert.Empty(t, d.DiagnosticsSnapshot(cwd))
	assert.Len(t, d.DiagnosticsSnapshot(other), 1)
}
