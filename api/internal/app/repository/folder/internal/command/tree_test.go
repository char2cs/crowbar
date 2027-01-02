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

	_, err := w.writer.Create(ctx, TestSpace, "a", NoParent, "A", EndOfLevel)
	require.NoError(t, err)
	created, err := w.writer.Create(ctx, TestSpace, "b", NoParent, "B", EndOfLevel)
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, Orders(created, NoParent))

	moved, err := w.writer.Move(ctx, TestSpace, "b", "a", 0, idleThreads{})
	require.NoError(t, err)
	assert.Equal(t, []string{"a"}, Orders(moved, NoParent))
	assert.Equal(t, []string{"b"}, Orders(moved, "a"))

	_, err = w.writer.Create(ctx, TestSpace, "c", "a", "C", EndOfLevel)
	require.NoError(t, err)
	reordered, err := w.writer.Move(ctx, TestSpace, "b", "a", EndOfLevel, idleThreads{})
	require.NoError(t, err)
	assert.Equal(t, []string{"c", "b"}, Orders(reordered, "a"))

	deleted, err := w.writer.Delete(ctx, TestSpace, "a", idleThreads{})
	require.NoError(t, err)
	assert.Equal(t, []string{"c", "b"}, Orders(deleted, NoParent))
	assert.Equal(t, []string{"c", "b"}, Orders(w.tree(t, TestSpace), NoParent))
}

func TestWriter_RenamePersistsTheLabel(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, TestSpace, "a", NoParent, "A", 0)
	require.NoError(t, err)

	_, err = w.writer.Rename(ctx, TestSpace, "a", "Renamed")

	require.NoError(t, err)
	stored, found := w.tree(t, TestSpace).Folder("a")
	require.True(t, found)
	assert.Equal(t, "Renamed", stored.Style.Label)
}

func TestWriter_RefusedEditsLeaveTheStoredTreeUnchanged(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, TestSpace, "a", NoParent, "A", 0)
	require.NoError(t, err)
	w.upsertOwned(t, TestSpace, "own", "own-key")

	_, moveErr := w.writer.Move(ctx, TestSpace, "a", "a", 0, idleThreads{})
	_, deleteErr := w.writer.Delete(ctx, TestSpace, "own", idleThreads{})

	assert.Equal(t, problem.TreeCycle, problem.CodeOf(moveErr))
	assert.Equal(t, problem.Forbidden, problem.CodeOf(deleteErr))
	assert.Equal(t, []string{"a", "own"}, Orders(w.tree(t, TestSpace), NoParent))
}
