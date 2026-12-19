package writer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestWriter_TreeEditsPersistAndReturnTheTree(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)

	_, err := w.writer.Create(ctx, spy.TestSpace, "a", spy.NoParent, "A", spy.EndOfLevel)
	require.NoError(t, err)
	created, err := w.writer.Create(ctx, spy.TestSpace, "b", spy.NoParent, "B", spy.EndOfLevel)
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, spy.Orders(created, spy.NoParent))

	moved, err := w.writer.Move(ctx, spy.TestSpace, "b", "a", 0, idleThreads{})
	require.NoError(t, err)
	assert.Equal(t, []string{"a"}, spy.Orders(moved, spy.NoParent))
	assert.Equal(t, []string{"b"}, spy.Orders(moved, "a"))

	_, err = w.writer.Create(ctx, spy.TestSpace, "c", "a", "C", spy.EndOfLevel)
	require.NoError(t, err)
	reordered, err := w.writer.Reorder(ctx, spy.TestSpace, "b", spy.EndOfLevel, idleThreads{})
	require.NoError(t, err)
	assert.Equal(t, []string{"c", "b"}, spy.Orders(reordered, "a"))

	deleted, err := w.writer.Delete(ctx, spy.TestSpace, "a", idleThreads{})
	require.NoError(t, err)
	assert.Equal(t, []string{"c", "b"}, spy.Orders(deleted, spy.NoParent))
	assert.Equal(t, []string{"c", "b"}, spy.Orders(w.tree(t, spy.TestSpace), spy.NoParent))
}

func TestWriter_RenamePersistsTheLabel(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, spy.TestSpace, "a", spy.NoParent, "A", 0)
	require.NoError(t, err)

	_, err = w.writer.Rename(ctx, spy.TestSpace, "a", "Renamed")

	require.NoError(t, err)
	stored, found := w.tree(t, spy.TestSpace).Folder("a")
	require.True(t, found)
	assert.Equal(t, "Renamed", stored.Style.Label)
}

func TestWriter_RefusedEditsLeaveTheStoredTreeUnchanged(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, spy.TestSpace, "a", spy.NoParent, "A", 0)
	require.NoError(t, err)
	w.upsertOwned(t, spy.TestSpace, "own", "own-key")

	_, moveErr := w.writer.Move(ctx, spy.TestSpace, "a", "a", 0, idleThreads{})
	_, deleteErr := w.writer.Delete(ctx, spy.TestSpace, "own", idleThreads{})

	assert.Equal(t, problem.TreeCycle, problem.CodeOf(moveErr))
	assert.Equal(t, problem.Forbidden, problem.CodeOf(deleteErr))
	assert.Equal(t, []string{"a", "own"}, spy.Orders(w.tree(t, spy.TestSpace), spy.NoParent))
}
