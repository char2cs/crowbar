package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriter_DetachThenReattachByKey(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, testSpace, "own", "key")
	owner := extensionOwner(t, gitOwner)

	detached, err := w.writer.Detach(ctx, testSpace, "own")
	require.NoError(t, err)
	stored, _ := detached.Folder("own")
	assert.True(t, stored.Detached)

	reattached, err := w.writer.Reattach(ctx, testSpace, owner, "key")
	require.NoError(t, err)
	stored, _ = reattached.Folder("own")
	assert.False(t, stored.Detached)
}

func TestWriter_DetachAllThenDeleteEmptyRemovesTheOwnersFolders(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, testSpace, "own", "key")
	owner := extensionOwner(t, gitOwner)

	detached, err := w.writer.DetachAllOf(ctx, testSpace, owner)
	require.NoError(t, err)
	stored, _ := detached.Folder("own")
	assert.True(t, stored.Detached)

	tree, err := w.writer.DeleteEmptyOf(ctx, testSpace, owner, idleThreads{})

	require.NoError(t, err)
	assert.Empty(t, tree.Folders())
	assert.Empty(t, w.tree(t, testSpace).Folders())
}
