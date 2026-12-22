package lsp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/location"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	domainlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeLocator struct {
	roots map[string]string
	err   error
}

func (f fakeLocator) Locate(
	_ context.Context,
	id string,
) (
	at location.Location,
	err error,
) {
	if f.err != nil {
		return location.Location{}, f.err
	}
	root, found := f.roots[id]
	if !found {
		return location.Location{}, problem.ErrNotFound
	}
	return location.Location{Root: root}, nil
}

type fakeDiagnostics struct {
	held     map[string][]domainlsp.Diagnostic
	released []string
}

func (f *fakeDiagnostics) DiagnosticsSnapshot(
	cwd string,
) []domainlsp.Diagnostic {
	return f.held[cwd]
}

func (f *fakeDiagnostics) Release(
	_ context.Context,
	cwd string,
) {
	f.released = append(f.released, cwd)
}

func located() fakeLocator {
	return fakeLocator{roots: map[string]string{"t1": "/w/a", "t2": "/w/a", "s1": "/w/b"}}
}

func diagnosed() *fakeDiagnostics {
	return &fakeDiagnostics{held: map[string][]domainlsp.Diagnostic{
		"/w/a": {{Message: "unused"}},
		"/w/b": {{Message: "other"}},
	}}
}

func TestSourceLsp_ReadSnapshotsTheDiagnosticsOfTheScopesDirectory(t *testing.T) {
	src := lsp.New(located(), diagnosed())

	snap, err := src.Read(t.Context(), "t1")

	require.NoError(t, err)
	require.Len(t, snap.Frames, 1)
	assert.Equal(t, wire.FrameSignal, snap.Frames[0].T)
	assert.Equal(t, wire.SignalDiagnostics, snap.Frames[0].Kind)
	assert.Contains(t, string(snap.Frames[0].Data), `"wsId":"t1"`)
	assert.Contains(t, string(snap.Frames[0].Data), "unused")
	assert.Empty(t, snap.Cursor)
}

func TestSourceLsp_ReadWithNoDiagnosticsSnapshotsNothing(t *testing.T) {
	snap, err := lsp.New(located(), &fakeDiagnostics{}).Read(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, snap.Frames)
}

func TestSourceLsp_ReadOfAnUnknownIDIsNotFound(t *testing.T) {
	_, err := lsp.New(located(), diagnosed()).Read(t.Context(), "nope")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
