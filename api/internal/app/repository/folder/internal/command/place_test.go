package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestWriter_PlaceIsIdempotentAndDropRemovesTheRow(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, TestSpace, "home", NoParent, "home", 0)
	require.NoError(t, err)
	at := folder.Placement{Folder: "home"}

	require.NoError(t, w.writer.Place(ctx, TestSpace, domainthread.ID("t1"), at, WorkingSet{}))
	require.NoError(t, w.writer.Place(ctx, TestSpace, domainthread.ID("t1"), at, WorkingSet{}))

	placed, found := w.tree(t, TestSpace).Placement("t1")
	require.True(t, found)
	assert.Equal(t, "home", placed.Folder)
	assert.Equal(t, []string{"t1"}, Orders(w.tree(t, TestSpace), "home"))

	require.NoError(t, w.writer.Drop(ctx, TestSpace, domainthread.ID("t1"), WorkingSet{}))

	assert.Empty(t, w.tree(t, TestSpace).Placements())
}

func TestWriter_PlaceAndDropRefuseAWorkingThread(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, TestSpace, "home", NoParent, "home", 0)
	require.NoError(t, err)
	_, err = w.writer.Create(ctx, TestSpace, "away", NoParent, "away", 0)
	require.NoError(t, err)
	thread := domainthread.ID("t1")
	require.NoError(t, w.writer.Place(ctx, TestSpace, thread, folder.Placement{Folder: "home"}, WorkingSet{}))
	working := WorkingSet{thread: true}

	moved := w.writer.Place(ctx, TestSpace, thread, folder.Placement{Folder: "away"}, working)
	dropped := w.writer.Drop(ctx, TestSpace, thread, working)

	require.Error(t, moved)
	require.Error(t, dropped)
	placed, found := w.tree(t, TestSpace).Placement(thread)
	require.True(t, found)
	assert.Equal(t, "home", placed.Folder)
}

func TestWriter_DropOfAnUnplacedThreadWritesNothingToAForgottenSpace(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, TestSpace, "own", "key")
	require.NoError(t, w.writer.Forget(ctx, TestSpace))

	require.NoError(t, w.writer.Drop(ctx, TestSpace, domainthread.ID("gone"), WorkingSet{}))

	held, err := w.rows.Get(ctx, TestSpace)
	require.NoError(t, err)
	assert.Zero(t, held.Rev)
}
