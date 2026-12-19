package document_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/fixture"
)

func notifiedVersion(
	t *testing.T,
	c fixture.Call,
) any {
	t.Helper()
	return fixture.As[map[string]any](t, fixture.As[map[string]any](t, c.Params)["textDocument"])["version"]
}

func TestDidChange_VersionsIncreaseAndResetOnReopen(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)
	ctx := context.Background()

	require.NoError(t, r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "a"))
	require.NoError(t, r.Docs.DidChange(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "ab"))
	require.NoError(t, r.Docs.DidChange(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "abc"))
	require.NoError(t, r.Docs.DidClose(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile))
	require.NoError(t, r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "x"))
	require.NoError(t, r.Docs.DidChange(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "xy"))

	nots := fake.Notifies()
	require.Len(t, nots, 6)
	assert.Equal(t, 1, notifiedVersion(t, nots[0]))
	assert.Equal(t, 2, notifiedVersion(t, nots[1]))
	assert.Equal(t, 3, notifiedVersion(t, nots[2]))
	assert.Equal(t, 1, notifiedVersion(t, nots[4]))
	assert.Equal(t, 2, notifiedVersion(t, nots[5]))
}

func TestDidChange_WithoutOpenStartsAtVersionTwo(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)

	require.NoError(t, r.Docs.DidChange(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile, "x"))

	assert.Equal(t, 2, notifiedVersion(t, fake.Notifies()[0]))
}

func TestDocumentSync_ForwardsEachNotification(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		method string
		run    func(r *fixture.Rig) error
	}{
		{"didOpen", "textDocument/didOpen", func(r *fixture.Rig) error {
			return r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "package main")
		}},
		{"didChange", "textDocument/didChange", func(r *fixture.Rig) error {
			return r.Docs.DidChange(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "package main // edited")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fixture.NewServer(fixture.NullResult)
			r := fixture.NewRig(fake)

			require.NoError(t, tt.run(r))

			nots := fake.Notifies()
			require.Len(t, nots, 1)
			assert.Equal(t, tt.method, nots[0].Method)
		})
	}
}

func TestDidClose_ForwardsAfterOpen(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)
	ctx := context.Background()

	require.NoError(t, r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "package main"))
	require.NoError(t, r.Docs.DidClose(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile))

	nots := fake.Notifies()
	require.Len(t, nots, 2)
	assert.Equal(t, "textDocument/didOpen", nots[0].Method)
	assert.Equal(t, "textDocument/didClose", nots[1].Method)
}

func TestDidClose_WithoutOpenIsNoOp(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)

	require.NoError(t, r.Docs.DidClose(context.Background(), fixture.Cwd, fixture.Tree, fixture.GoFile))

	assert.Empty(t, fake.Notifies())
	assert.Equal(t, 0, fake.CloseCount())
}

func TestDidSave_RidesTheOpenDocumentsServerOnly(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)
	ctx := context.Background()

	require.NoError(t, r.Docs.DidSave(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile))
	assert.Equal(t, 0, r.SpawnCount(), "didSave must not spawn a server")
	assert.Empty(t, fake.Notifies())

	require.NoError(t, r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "a"))
	require.NoError(t, r.Docs.DidSave(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile))
	nots := fake.Notifies()
	require.Len(t, nots, 2)
	assert.Equal(t, "textDocument/didSave", nots[1].Method)

	require.NoError(t, r.Docs.DidClose(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile))
	assert.Equal(t, 1, fake.CloseCount(), "didSave must not leak a ref")
}

func TestDidOpen_RefusesADocumentOutsideTheWorktree(t *testing.T) {
	paths := []string{"/elsewhere/main.go", "../sibling/main.go", "/tree/../other/main.go"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			fake := fixture.NewServer(fixture.NullResult)
			r := fixture.NewRig(fake)

			err := r.Docs.DidOpen(context.Background(), fixture.Cwd, fixture.Tree, path, "go", "package main")

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, fake.Notifies(), "nothing reaches the server")
			assert.Equal(t, 0, r.SpawnCount(), "no server is spawned for it")
		})
	}
}

func TestOpenKeepsServerWarm_CloseTearsDown(t *testing.T) {
	fake := fixture.NewServer(`{"items":[]}`)
	r := fixture.NewRig(fake)
	ctx := context.Background()

	require.NoError(t, r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "package main"))
	callback := fake.DiagCallback()
	require.NotNil(t, callback)
	callback(domlsp.DiagnosticsEvent{WsID: fixture.Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "boom"}}})
	require.Len(t, r.Diag.DiagnosticsSnapshot(fixture.Cwd), 1)

	for range 3 {
		_, err := r.Requests.Completion(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, fixture.Pos())
		require.NoError(t, err)
	}
	assert.Equal(t, 1, r.SpawnCount(), "the open document keeps a single server warm")
	assert.Equal(t, 0, fake.CloseCount(), "server must not be torn down while the doc is open")

	require.NoError(t, r.Docs.DidClose(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile))

	assert.Equal(t, 1, r.SpawnCount(), "close spawns nothing new")
	assert.Equal(t, 1, fake.CloseCount(), "close drops the last ref and tears the server down")
	assert.Empty(t, r.Diag.DiagnosticsSnapshot(fixture.Cwd), "releasing the last ref evicts the snapshot")
}

func TestDidChange_IsRefNeutral(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)
	ctx := context.Background()

	require.NoError(t, r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "package main"))
	for range 3 {
		require.NoError(t, r.Docs.DidChange(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "package main // edit"))
	}
	assert.Equal(t, 1, r.SpawnCount(), "didChange reuses the warm server")
	assert.Equal(t, 0, fake.CloseCount(), "didChange must not tear the server down")

	require.NoError(t, r.Docs.DidClose(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile))
	assert.Equal(t, 1, fake.CloseCount(), "only the matching close tears the server down")
}

func TestEvict_ForgetsOnlyThatSessionsVersions(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)
	ctx := context.Background()
	const other = "/threads/two"

	require.NoError(t, r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "a"))
	require.NoError(t, r.Docs.DidOpen(ctx, other, fixture.Tree, fixture.GoFile, "go", "a"))
	require.NoError(t, r.Docs.DidChange(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "b"))
	require.NoError(t, r.Docs.DidChange(ctx, other, fixture.Tree, fixture.GoFile, "b"))

	r.Docs.Evict(fixture.Cwd)

	require.NoError(t, r.Docs.DidChange(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "c"))
	require.NoError(t, r.Docs.DidChange(ctx, other, fixture.Tree, fixture.GoFile, "c"))
	nots := fake.Notifies()
	assert.Equal(t, 2, notifiedVersion(t, nots[4]), "evicted session restarts its counter")
	assert.Equal(t, 3, notifiedVersion(t, nots[5]), "other session keeps counting")
}

func TestDocumentSync_FailuresCarryTheMethod(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		setup  func(f *fixture.Server)
		run    func(r *fixture.Rig) error
		method string
	}{
		{
			name:  "didOpen server error",
			setup: func(f *fixture.Server) { f.NotErr = errors.New("boom") },
			run: func(r *fixture.Rig) error {
				return r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "x")
			},
			method: "lsp: textDocument/didOpen",
		},
		{
			name:  "didChange spawn error",
			setup: func(f *fixture.Server) { f.SpawnErr = errors.New("spawn failed") },
			run: func(r *fixture.Rig) error {
				return r.Docs.DidChange(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "x")
			},
			method: "lsp: textDocument/didChange",
		},
		{
			name:  "didOpen spawn error",
			setup: func(f *fixture.Server) { f.SpawnErr = errors.New("spawn failed") },
			run: func(r *fixture.Rig) error {
				return r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, fixture.GoFile, "go", "x")
			},
			method: "lsp: textDocument/didOpen",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fixture.NewServer(fixture.NullResult)
			tt.setup(fake)
			r := fixture.NewRig(fake)

			err := tt.run(r)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.method)
		})
	}
}

func TestDocumentSync_UnsupportedFileIsNoOp(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	r := fixture.NewRig(fake)
	ctx := context.Background()
	const unsupported = "/tree/notes.unknownext"

	require.NoError(t, r.Docs.DidOpen(ctx, fixture.Cwd, fixture.Tree, unsupported, "text", "x"))
	require.NoError(t, r.Docs.DidChange(ctx, fixture.Cwd, fixture.Tree, unsupported, "y"))
	require.NoError(t, r.Docs.DidSave(ctx, fixture.Cwd, fixture.Tree, unsupported))
	require.NoError(t, r.Docs.DidClose(ctx, fixture.Cwd, fixture.Tree, unsupported))

	assert.Empty(t, fake.Notifies())
	assert.Equal(t, 0, r.SpawnCount())
}
