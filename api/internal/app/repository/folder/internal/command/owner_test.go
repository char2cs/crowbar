package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWriter_UpsertIsIdempotentPerOwnerKey(t *testing.T) {
	w := openWriter(t)

	w.upsertOwned(t, TestSpace, "first", "key")
	tree := w.upsertOwned(t, TestSpace, "first", "key")

	assert.Len(t, tree.Folders(), 1)
	stored, found := tree.Folder("first")
	require.True(t, found)
	assert.Equal(t, uint64(1), stored.Rev)
}

func TestWriter_UpsertRefusesAStaleRev(t *testing.T) {
	w := openWriter(t)
	w.upsertOwned(t, TestSpace, "own", "key")

	_, err := w.writer.Upsert(context.Background(), commandowner.Upsert{
		Space:       TestSpace,
		Owner:       ExtensionOwner(t, GitOwner),
		Key:         "key",
		ExpectedRev: 9,
		Spec:        commandowner.Spec{State: folder.Ready()},
	})

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestWriter_RemoveDeletesAReadyFolder(t *testing.T) {
	w := openWriter(t)
	w.upsertOwned(t, TestSpace, "own", "key")

	tree, err := w.writer.Remove(context.Background(), commandowner.Remove{
		Space:   TestSpace,
		Owner:   ExtensionOwner(t, GitOwner),
		Key:     "key",
		Removal: commandowner.Removal{Origin: origin.UserOrigin()},
		Working: idleThreads{},
	})

	require.NoError(t, err)
	assert.Empty(t, tree.Folders())
	assert.Empty(t, w.tree(t, TestSpace).Folders())
}

func TestWriter_DetachThenReattachByKey(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, TestSpace, "own", "key")
	owner := ExtensionOwner(t, GitOwner)

	detached, err := w.writer.Detach(ctx, TestSpace, "own")
	require.NoError(t, err)
	stored, _ := detached.Folder("own")
	assert.True(t, stored.Detached)

	reattached, err := w.writer.Reattach(ctx, TestSpace, owner, "key")
	require.NoError(t, err)
	stored, _ = reattached.Folder("own")
	assert.False(t, stored.Detached)
}

func TestWriter_DetachAllThenDeleteEmptyRemovesTheOwnersFolders(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, TestSpace, "own", "key")
	owner := ExtensionOwner(t, GitOwner)

	detached, err := w.writer.DetachAllOf(ctx, TestSpace, owner)
	require.NoError(t, err)
	stored, _ := detached.Folder("own")
	assert.True(t, stored.Detached)

	tree, err := w.writer.DeleteEmptyOf(ctx, TestSpace, owner, idleThreads{})

	require.NoError(t, err)
	assert.Empty(t, tree.Folders())
	assert.Empty(t, w.tree(t, TestSpace).Folders())
}
