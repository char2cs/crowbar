package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWriter_TreeEditsPersistAndReturnTheTree(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)

	_, err := w.writer.Create(ctx, testSpace, "a", noParent, "A", endOfLevel)
	require.NoError(t, err)
	created, err := w.writer.Create(ctx, testSpace, "b", noParent, "B", endOfLevel)
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, orders(created, noParent))

	moved, err := w.writer.Move(ctx, testSpace, "b", "a", 0, idleThreads{})
	require.NoError(t, err)
	assert.Equal(t, []string{"a"}, orders(moved, noParent))
	assert.Equal(t, []string{"b"}, orders(moved, "a"))

	_, err = w.writer.Create(ctx, testSpace, "c", "a", "C", endOfLevel)
	require.NoError(t, err)
	reordered, err := w.writer.Reorder(ctx, testSpace, "b", endOfLevel, idleThreads{})
	require.NoError(t, err)
	assert.Equal(t, []string{"c", "b"}, orders(reordered, "a"))

	deleted, err := w.writer.Delete(ctx, testSpace, "a", idleThreads{})
	require.NoError(t, err)
	assert.Equal(t, []string{"c", "b"}, orders(deleted, noParent))
	assert.Equal(t, []string{"c", "b"}, orders(w.tree(t, testSpace), noParent))
}

func TestWriter_RenamePersistsTheLabel(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, testSpace, "a", noParent, "A", 0)
	require.NoError(t, err)

	_, err = w.writer.Rename(ctx, testSpace, "a", "Renamed")

	require.NoError(t, err)
	stored, found := w.tree(t, testSpace).Folder("a")
	require.True(t, found)
	assert.Equal(t, "Renamed", stored.Style.Label)
}

func TestWriter_RefusedEditsLeaveTheStoredTreeUnchanged(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, testSpace, "a", noParent, "A", 0)
	require.NoError(t, err)
	w.upsertOwned(t, testSpace, "own", "own-key")

	_, moveErr := w.writer.Move(ctx, testSpace, "a", "a", 0, idleThreads{})
	_, deleteErr := w.writer.Delete(ctx, testSpace, "own", idleThreads{})

	assert.Equal(t, problem.TreeCycle, problem.CodeOf(moveErr))
	assert.Equal(t, problem.Forbidden, problem.CodeOf(deleteErr))
	assert.Equal(t, []string{"a", "own"}, orders(w.tree(t, testSpace), noParent))
}
