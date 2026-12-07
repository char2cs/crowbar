package lsp

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func notifiedVersion(
	t *testing.T,
	c call,
) any {
	t.Helper()
	return as[map[string]any](t, as[map[string]any](t, c.params)["textDocument"])["version"]
}

func TestDidChange_VersionsIncreaseAndResetOnReopen(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)
	ctx := context.Background()

	require.NoError(t, r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "a"))
	require.NoError(t, r.docs.DidChange(ctx, cwd, tree, goFile, "ab"))
	require.NoError(t, r.docs.DidChange(ctx, cwd, tree, goFile, "abc"))
	require.NoError(t, r.docs.DidClose(ctx, cwd, tree, goFile))
	require.NoError(t, r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "x"))
	require.NoError(t, r.docs.DidChange(ctx, cwd, tree, goFile, "xy"))

	nots := fake.notifies()
	require.Len(t, nots, 6)
	assert.Equal(t, 1, notifiedVersion(t, nots[0]))
	assert.Equal(t, 2, notifiedVersion(t, nots[1]))
	assert.Equal(t, 3, notifiedVersion(t, nots[2]))
	assert.Equal(t, 1, notifiedVersion(t, nots[4]))
	assert.Equal(t, 2, notifiedVersion(t, nots[5]))
}

func TestDidChange_WithoutOpenStartsAtVersionTwo(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)

	require.NoError(t, r.docs.DidChange(context.Background(), cwd, tree, goFile, "x"))

	assert.Equal(t, 2, notifiedVersion(t, fake.notifies()[0]))
}

func TestDocumentSync_ForwardsEachNotification(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		method string
		run    func(r *rig) error
	}{
		{"didOpen", "textDocument/didOpen", func(r *rig) error {
			return r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "package main")
		}},
		{"didChange", "textDocument/didChange", func(r *rig) error {
			return r.docs.DidChange(ctx, cwd, tree, goFile, "package main // edited")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeServer(nullResult)
			r := newRig(fake)

			require.NoError(t, tt.run(r))

			nots := fake.notifies()
			require.Len(t, nots, 1)
			assert.Equal(t, tt.method, nots[0].method)
		})
	}
}

func TestDidClose_ForwardsAfterOpen(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)
	ctx := context.Background()

	require.NoError(t, r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "package main"))
	require.NoError(t, r.docs.DidClose(ctx, cwd, tree, goFile))

	nots := fake.notifies()
	require.Len(t, nots, 2)
	assert.Equal(t, "textDocument/didOpen", nots[0].method)
	assert.Equal(t, "textDocument/didClose", nots[1].method)
}

func TestDidClose_WithoutOpenIsNoOp(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)

	require.NoError(t, r.docs.DidClose(context.Background(), cwd, tree, goFile))

	assert.Empty(t, fake.notifies())
	assert.Equal(t, 0, fake.closeCount())
}

func TestDidSave_RidesTheOpenDocumentsServerOnly(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)
	ctx := context.Background()

	require.NoError(t, r.docs.DidSave(ctx, cwd, tree, goFile))
	assert.Equal(t, 0, r.spawnCount(), "didSave must not spawn a server")
	assert.Empty(t, fake.notifies())

	require.NoError(t, r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "a"))
	require.NoError(t, r.docs.DidSave(ctx, cwd, tree, goFile))
	nots := fake.notifies()
	require.Len(t, nots, 2)
	assert.Equal(t, "textDocument/didSave", nots[1].method)

	require.NoError(t, r.docs.DidClose(ctx, cwd, tree, goFile))
	assert.Equal(t, 1, fake.closeCount(), "didSave must not leak a ref")
}

func TestDidOpen_RefusesADocumentOutsideTheWorktree(t *testing.T) {
	paths := []string{"/elsewhere/main.go", "../sibling/main.go", "/tree/../other/main.go"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			fake := newFakeServer(nullResult)
			r := newRig(fake)

			err := r.docs.DidOpen(context.Background(), cwd, tree, path, "go", "package main")

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, fake.notifies(), "nothing reaches the server")
			assert.Equal(t, 0, r.spawnCount(), "no server is spawned for it")
		})
	}
}

func TestOpenKeepsServerWarm_CloseTearsDown(t *testing.T) {
	fake := newFakeServer(`{"items":[]}`)
	r := newRig(fake)
	ctx := context.Background()

	require.NoError(t, r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "package main"))
	callback := fake.diagCallback()
	require.NotNil(t, callback)
	callback(domlsp.DiagnosticsEvent{WsID: cwd, Diagnostics: []domlsp.Diagnostic{{Message: "boom"}}})
	require.Len(t, r.diag.DiagnosticsSnapshot(cwd), 1)

	for range 3 {
		_, err := r.requests.Completion(ctx, cwd, tree, goFile, pos())
		require.NoError(t, err)
	}
	assert.Equal(t, 1, r.spawnCount(), "the open document keeps a single server warm")
	assert.Equal(t, 0, fake.closeCount(), "server must not be torn down while the doc is open")

	require.NoError(t, r.docs.DidClose(ctx, cwd, tree, goFile))

	assert.Equal(t, 1, r.spawnCount(), "close spawns nothing new")
	assert.Equal(t, 1, fake.closeCount(), "close drops the last ref and tears the server down")
	assert.Empty(t, r.diag.DiagnosticsSnapshot(cwd), "releasing the last ref evicts the snapshot")
}

func TestDidChange_IsRefNeutral(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)
	ctx := context.Background()

	require.NoError(t, r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "package main"))
	for range 3 {
		require.NoError(t, r.docs.DidChange(ctx, cwd, tree, goFile, "package main // edit"))
	}
	assert.Equal(t, 1, r.spawnCount(), "didChange reuses the warm server")
	assert.Equal(t, 0, fake.closeCount(), "didChange must not tear the server down")

	require.NoError(t, r.docs.DidClose(ctx, cwd, tree, goFile))
	assert.Equal(t, 1, fake.closeCount(), "only the matching close tears the server down")
}

func TestEvict_ForgetsOnlyThatSessionsVersions(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)
	ctx := context.Background()
	const other = "/threads/two"

	require.NoError(t, r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "a"))
	require.NoError(t, r.docs.DidOpen(ctx, other, tree, goFile, "go", "a"))
	require.NoError(t, r.docs.DidChange(ctx, cwd, tree, goFile, "b"))
	require.NoError(t, r.docs.DidChange(ctx, other, tree, goFile, "b"))

	r.docs.evict(cwd)

	require.NoError(t, r.docs.DidChange(ctx, cwd, tree, goFile, "c"))
	require.NoError(t, r.docs.DidChange(ctx, other, tree, goFile, "c"))
	nots := fake.notifies()
	assert.Equal(t, 2, notifiedVersion(t, nots[4]), "evicted session restarts its counter")
	assert.Equal(t, 3, notifiedVersion(t, nots[5]), "other session keeps counting")
}

func TestDocumentSync_FailuresCarryTheMethod(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		setup  func(f *fakeServer)
		run    func(r *rig) error
		method string
	}{
		{
			name:   "didOpen server error",
			setup:  func(f *fakeServer) { f.notErr = errors.New("boom") },
			run:    func(r *rig) error { return r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "x") },
			method: "lsp: textDocument/didOpen",
		},
		{
			name:   "didChange spawn error",
			setup:  func(f *fakeServer) { f.spawnErr = errors.New("spawn failed") },
			run:    func(r *rig) error { return r.docs.DidChange(ctx, cwd, tree, goFile, "x") },
			method: "lsp: textDocument/didChange",
		},
		{
			name:   "didOpen spawn error",
			setup:  func(f *fakeServer) { f.spawnErr = errors.New("spawn failed") },
			run:    func(r *rig) error { return r.docs.DidOpen(ctx, cwd, tree, goFile, "go", "x") },
			method: "lsp: textDocument/didOpen",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeServer(nullResult)
			tt.setup(fake)
			r := newRig(fake)

			err := tt.run(r)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.method)
		})
	}
}

func TestDocumentSync_UnsupportedFileIsNoOp(t *testing.T) {
	fake := newFakeServer(nullResult)
	r := newRig(fake)
	ctx := context.Background()
	const unsupported = "/tree/notes.unknownext"

	require.NoError(t, r.docs.DidOpen(ctx, cwd, tree, unsupported, "text", "x"))
	require.NoError(t, r.docs.DidChange(ctx, cwd, tree, unsupported, "y"))
	require.NoError(t, r.docs.DidSave(ctx, cwd, tree, unsupported))
	require.NoError(t, r.docs.DidClose(ctx, cwd, tree, unsupported))

	assert.Empty(t, fake.notifies())
	assert.Equal(t, 0, r.spawnCount())
}
