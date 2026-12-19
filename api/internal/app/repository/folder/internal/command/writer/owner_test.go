package writer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWriter_UpsertIsIdempotentPerOwnerKey(t *testing.T) {
	w := openWriter(t)

	w.upsertOwned(t, spy.TestSpace, "first", "key")
	tree := w.upsertOwned(t, spy.TestSpace, "first", "key")

	assert.Len(t, tree.Folders(), 1)
	stored, found := tree.Folder("first")
	require.True(t, found)
	assert.Equal(t, uint64(1), stored.Rev)
}

func TestWriter_UpsertRefusesAStaleRev(t *testing.T) {
	w := openWriter(t)
	w.upsertOwned(t, spy.TestSpace, "own", "key")

	_, err := w.writer.Upsert(context.Background(), commandowner.OwnerUpsert{
		Space:       spy.TestSpace,
		Owner:       spy.ExtensionOwner(t, spy.GitOwner),
		Key:         "key",
		ExpectedRev: 9,
		Spec:        commandowner.OwnerSpec{State: folder.Ready()},
	})

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestWriter_RemoveDeletesAReadyFolder(t *testing.T) {
	w := openWriter(t)
	w.upsertOwned(t, spy.TestSpace, "own", "key")

	tree, err := w.writer.Remove(context.Background(), commandowner.OwnerRemove{
		Space:   spy.TestSpace,
		Owner:   spy.ExtensionOwner(t, spy.GitOwner),
		Key:     "key",
		Removal: commandowner.OwnerRemoval{Origin: origin.User()},
		Working: idleThreads{},
	})

	require.NoError(t, err)
	assert.Empty(t, tree.Folders())
	assert.Empty(t, w.tree(t, spy.TestSpace).Folders())
}

func TestWriter_DetachThenReattachByKey(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, spy.TestSpace, "own", "key")
	owner := spy.ExtensionOwner(t, spy.GitOwner)

	detached, err := w.writer.Detach(ctx, spy.TestSpace, "own")
	require.NoError(t, err)
	stored, _ := detached.Folder("own")
	assert.True(t, stored.Detached)

	reattached, err := w.writer.Reattach(ctx, spy.TestSpace, owner, "key")
	require.NoError(t, err)
	stored, _ = reattached.Folder("own")
	assert.False(t, stored.Detached)
}

func TestWriter_DetachAllThenDeleteEmptyRemovesTheOwnersFolders(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, spy.TestSpace, "own", "key")
	owner := spy.ExtensionOwner(t, spy.GitOwner)

	detached, err := w.writer.DetachAllOf(ctx, spy.TestSpace, owner)
	require.NoError(t, err)
	stored, _ := detached.Folder("own")
	assert.True(t, stored.Detached)

	tree, err := w.writer.DeleteEmptyOf(ctx, spy.TestSpace, owner, idleThreads{})

	require.NoError(t, err)
	assert.Empty(t, tree.Folders())
	assert.Empty(t, w.tree(t, spy.TestSpace).Folders())
}
