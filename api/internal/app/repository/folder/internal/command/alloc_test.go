package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	commandalloc "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/icon"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWriter_AllocateReplaysTheFirstPathForTheSameKey(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)

	first, err := w.writer.Allocate(ctx, TestSpace, Extension, "feat", "call-1")
	require.NoError(t, err)
	replay, err := w.writer.Allocate(ctx, TestSpace, Extension, "feat", "call-1")
	require.NoError(t, err)
	next, err := w.writer.Allocate(ctx, TestSpace, Extension, "feat", "call-2")
	require.NoError(t, err)

	assert.Equal(t, ExtDir+"feat.1", first)
	assert.Equal(t, first, replay)
	assert.Equal(t, ExtDir+"feat.2", next)
}

func TestWriter_RegisteredPathsCountTowardsTheNextGeneration(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	require.NoError(t, w.writer.RegisterAllocation(ctx, TestSpace, Extension, ExtDir+"feat.4"))

	path, err := w.writer.Allocate(ctx, TestSpace, Extension, "feat", "call-1")

	require.NoError(t, err)
	assert.Equal(t, ExtDir+"feat.5", path)
}

func TestWriter_AllocateRefusesAnEmptyExtension(t *testing.T) {
	_, err := openWriter(t).writer.Allocate(context.Background(), TestSpace, "", "feat", "call-1")

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestWriter_RegisterRefusesAPathHeldByAnotherExtension(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	require.NoError(t, w.writer.RegisterAllocation(ctx, TestSpace, Extension, ImportedPath))

	err := w.writer.RegisterAllocation(ctx, TestSpace, "flow", ImportedPath)

	assert.Equal(t, problem.Conflict, problem.CodeOf(err))
	held, err := w.rows.Get(ctx, TestSpace)
	require.NoError(t, err)
	assert.True(t, commandalloc.Held(&ledger.Aggregate{Allocations: held.Allocations}, Extension, ImportedPath))
}

func TestWriter_ImportStoresTheImageAndPointsTheFolderAtIt(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	image := []byte("an image")
	imported := OwnedFolder(t, WorktreeID, NoParent, ExtensionOwner(t, Extension), RepoKey)

	require.NoError(t, w.writer.Import(ctx, imported, ImportedPath, image))

	held, err := w.rows.Get(ctx, TestSpace)
	require.NoError(t, err)
	stored, found := held.Tree.Folder(WorktreeID)
	require.True(t, found)
	assert.Equal(t, icon.Ref(image), stored.Style.Icon)
	assert.True(t, commandalloc.Held(&ledger.Aggregate{Allocations: held.Allocations}, Extension, ImportedPath))
	kept, err := w.blobs.Get(blob.RefPrefix + digestOf(image))
	require.NoError(t, err)
	assert.Equal(t, image, kept)
}

func TestWriter_ImportWithoutAnImageLeavesTheIconAlone(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	imported := OwnedFolder(t, WorktreeID, NoParent, ExtensionOwner(t, Extension), RepoKey)

	require.NoError(t, w.writer.Import(ctx, imported, "", nil))

	held, err := w.rows.Get(ctx, TestSpace)
	require.NoError(t, err)
	stored, found := held.Tree.Folder(WorktreeID)
	require.True(t, found)
	assert.Empty(t, stored.Style.Icon)
}

func TestWriter_SetIgnorePatternsReplacesAndDetachDropsThem(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Upsert(ctx, commandowner.Upsert{
		Space: TestSpace,
		Owner: ExtensionOwner(t, GitOwner),
		Key:   "key",
		ID:    "own",
		Spec:  commandowner.Spec{Path: "/src/crowbar", State: folder.Ready()},
		Paths: AllowedPaths{"/src/crowbar": true},
	})
	require.NoError(t, err)
	set := func(patterns ...string) {
		_, err := w.writer.SetIgnorePatterns(ctx, ignore.Set{
			Space:    TestSpace,
			Owner:    ExtensionOwner(t, GitOwner),
			ID:       "own",
			Patterns: patterns,
			Paths:    AllowedPaths{"/src/crowbar": true},
		})
		require.NoError(t, err)
	}

	set("build/", "dist/")
	set("dist/")

	held, err := w.rows.Get(ctx, TestSpace)
	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"own": {"dist/"}}, held.Ignore)

	_, err = w.writer.Detach(ctx, TestSpace, "own")
	require.NoError(t, err)

	held, err = w.rows.Get(ctx, TestSpace)
	require.NoError(t, err)
	assert.Empty(t, held.Ignore)
}
