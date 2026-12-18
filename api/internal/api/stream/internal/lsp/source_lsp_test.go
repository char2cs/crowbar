package lsp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type fakeDiagnostics map[string][]domainlsp.Diagnostic

func (f fakeDiagnostics) DiagnosticsSnapshot(
	cwd string,
) []domainlsp.Diagnostic {
	return f[cwd]
}

func TestSourceLsp_ReadSnapshotsTheDiagnosticsOfTheCwd(t *testing.T) {
	src := lsp.NewSourceLsp(fakeDiagnostics{
		"/w/a": {{Message: "unused"}},
		"/w/b": {{Message: "other"}},
	})

	snap, err := src.Read(t.Context(), "/w/a")

	require.NoError(t, err)
	require.Len(t, snap.Frames, 1)
	assert.Equal(t, event.FrameSignal, snap.Frames[0].T)
	assert.Equal(t, event.SignalDiagnostics, snap.Frames[0].Kind)
	assert.Contains(t, string(snap.Frames[0].Data), `"wsId":"/w/a"`)
	assert.Contains(t, string(snap.Frames[0].Data), "unused")
	assert.Empty(t, snap.Cursor)
}

func TestSourceLsp_ReadWithNoDiagnosticsSnapshotsNothing(t *testing.T) {
	snap, err := lsp.NewSourceLsp(fakeDiagnostics{}).Read(t.Context(), "/w/none")

	require.NoError(t, err)
	assert.Empty(t, snap.Frames)
}
