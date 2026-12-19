package writer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	commandalloc "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/icon"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWriter_AllocateReplaysTheFirstPathForTheSameKey(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)

	first, err := w.writer.Allocate(ctx, spy.TestSpace, spy.Extension, "feat", "call-1")
	require.NoError(t, err)
	replay, err := w.writer.Allocate(ctx, spy.TestSpace, spy.Extension, "feat", "call-1")
	require.NoError(t, err)
	next, err := w.writer.Allocate(ctx, spy.TestSpace, spy.Extension, "feat", "call-2")
	require.NoError(t, err)

	assert.Equal(t, spy.ExtDir+"feat.1", first)
	assert.Equal(t, first, replay)
	assert.Equal(t, spy.ExtDir+"feat.2", next)
}

func TestWriter_RegisteredPathsCountTowardsTheNextGeneration(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	require.NoError(t, w.writer.RegisterAllocation(ctx, spy.TestSpace, spy.Extension, spy.ExtDir+"feat.4"))

	path, err := w.writer.Allocate(ctx, spy.TestSpace, spy.Extension, "feat", "call-1")

	require.NoError(t, err)
	assert.Equal(t, spy.ExtDir+"feat.5", path)
}

func TestWriter_AllocateRefusesAnEmptyExtension(t *testing.T) {
	_, err := openWriter(t).writer.Allocate(context.Background(), spy.TestSpace, "", "feat", "call-1")

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestWriter_RegisterRefusesAPathHeldByAnotherExtension(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	require.NoError(t, w.writer.RegisterAllocation(ctx, spy.TestSpace, spy.Extension, spy.ImportedPath))

	err := w.writer.RegisterAllocation(ctx, spy.TestSpace, "flow", spy.ImportedPath)

	assert.Equal(t, problem.Conflict, problem.CodeOf(err))
	held, err := w.rows.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	assert.True(t, commandalloc.Allocated(&ledger.Aggregate{Allocations: held.Allocations}, spy.Extension, spy.ImportedPath))
}

func TestWriter_ImportStoresTheImageAndPointsTheFolderAtIt(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	image := []byte("an image")
	imported := spy.OwnedFolder(t, spy.WorktreeID, spy.NoParent, spy.ExtensionOwner(t, spy.Extension), spy.RepoKey)

	require.NoError(t, w.writer.Import(ctx, imported, spy.ImportedPath, image))

	held, err := w.rows.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	stored, found := held.Tree.Folder(spy.WorktreeID)
	require.True(t, found)
	assert.Equal(t, icon.IconRef(image), stored.Style.Icon)
	assert.True(t, commandalloc.Allocated(&ledger.Aggregate{Allocations: held.Allocations}, spy.Extension, spy.ImportedPath))
	kept, err := w.blobs.Get(blob.RefPrefix + digestOf(image))
	require.NoError(t, err)
	assert.Equal(t, image, kept)
}

func TestWriter_ImportWithoutAnImageLeavesTheIconAlone(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	imported := spy.OwnedFolder(t, spy.WorktreeID, spy.NoParent, spy.ExtensionOwner(t, spy.Extension), spy.RepoKey)

	require.NoError(t, w.writer.Import(ctx, imported, "", nil))

	held, err := w.rows.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	stored, found := held.Tree.Folder(spy.WorktreeID)
	require.True(t, found)
	assert.Empty(t, stored.Style.Icon)
}

func TestWriter_SetIgnorePatternsReplacesAndDetachDropsThem(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Upsert(ctx, commandowner.OwnerUpsert{
		Space: spy.TestSpace,
		Owner: spy.ExtensionOwner(t, spy.GitOwner),
		Key:   "key",
		ID:    "own",
		Spec:  commandowner.OwnerSpec{Path: "/src/crowbar", State: folder.Ready()},
		Paths: spy.AllowedPaths{"/src/crowbar": true},
	})
	require.NoError(t, err)
	set := func(patterns ...string) {
		_, err := w.writer.SetIgnorePatterns(ctx, ignore.IgnoreSet{
			Space:    spy.TestSpace,
			Owner:    spy.ExtensionOwner(t, spy.GitOwner),
			ID:       "own",
			Patterns: patterns,
			Paths:    spy.AllowedPaths{"/src/crowbar": true},
		})
		require.NoError(t, err)
	}

	set("build/", "dist/")
	set("dist/")

	held, err := w.rows.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"own": {"dist/"}}, held.Ignore)

	_, err = w.writer.Detach(ctx, spy.TestSpace, "own")
	require.NoError(t, err)

	held, err = w.rows.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	assert.Empty(t, held.Ignore)
}
