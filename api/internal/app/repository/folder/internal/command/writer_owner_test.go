package command_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWriter_UpsertIsIdempotentPerOwnerKey(t *testing.T) {
	w := openWriter(t)

	w.upsertOwned(t, testSpace, "first", "key")
	tree := w.upsertOwned(t, testSpace, "first", "key")

	assert.Len(t, tree.Folders(), 1)
	stored, found := tree.Folder("first")
	require.True(t, found)
	assert.Equal(t, uint64(1), stored.Rev)
}

func TestWriter_UpsertRefusesAStaleRev(t *testing.T) {
	w := openWriter(t)
	w.upsertOwned(t, testSpace, "own", "key")

	_, err := w.writer.Upsert(context.Background(), command.OwnerUpsert{
		Space:       testSpace,
		Owner:       extensionOwner(t, gitOwner),
		Key:         "key",
		ExpectedRev: 9,
		Spec:        command.OwnerSpec{State: folder.Ready()},
	})

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestWriter_RemoveDeletesAReadyFolder(t *testing.T) {
	w := openWriter(t)
	w.upsertOwned(t, testSpace, "own", "key")

	tree, err := w.writer.Remove(context.Background(), command.OwnerRemove{
		Space:   testSpace,
		Owner:   extensionOwner(t, gitOwner),
		Key:     "key",
		Removal: command.OwnerRemoval{Origin: origin.User()},
		Working: idleThreads{},
	})

	require.NoError(t, err)
	assert.Empty(t, tree.Folders())
	assert.Empty(t, w.tree(t, testSpace).Folders())
}
