package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
)

func TestWriter_ImportStoresTheImageAndPointsTheFolderAtIt(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	image := []byte("an image")
	imported := ownedFolder(t, worktreeID, noParent, extensionOwner(t, extension), repoKey)

	require.NoError(t, w.writer.Import(ctx, imported, importedPath, image))

	held, err := w.rows.Get(ctx, testSpace)
	require.NoError(t, err)
	stored, found := held.Tree.Folder(worktreeID)
	require.True(t, found)
	assert.Equal(t, command.IconRef(image), stored.Style.Icon)
	assert.True(t, command.Allocated(&ledger.Aggregate{Allocations: held.Allocations}, extension, importedPath))
	kept, err := w.blobs.Get(blob.RefPrefix + digestOf(image))
	require.NoError(t, err)
	assert.Equal(t, image, kept)
}

func TestWriter_ImportWithoutAnImageLeavesTheIconAlone(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	imported := ownedFolder(t, worktreeID, noParent, extensionOwner(t, extension), repoKey)

	require.NoError(t, w.writer.Import(ctx, imported, "", nil))

	held, err := w.rows.Get(ctx, testSpace)
	require.NoError(t, err)
	stored, found := held.Tree.Folder(worktreeID)
	require.True(t, found)
	assert.Empty(t, stored.Style.Icon)
}
