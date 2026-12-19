package writer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestWriter_PlaceIsIdempotentAndDropRemovesTheRow(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, spy.TestSpace, "home", spy.NoParent, "home", 0)
	require.NoError(t, err)
	at := folder.Placement{Folder: "home"}

	require.NoError(t, w.writer.Place(ctx, spy.TestSpace, domainthread.ID("t1"), at, spy.WorkingSet{}))
	require.NoError(t, w.writer.Place(ctx, spy.TestSpace, domainthread.ID("t1"), at, spy.WorkingSet{}))

	placed, found := w.tree(t, spy.TestSpace).Placement("t1")
	require.True(t, found)
	assert.Equal(t, "home", placed.Folder)
	assert.Equal(t, []string{"t1"}, spy.Orders(w.tree(t, spy.TestSpace), "home"))

	require.NoError(t, w.writer.Drop(ctx, spy.TestSpace, domainthread.ID("t1"), spy.WorkingSet{}))

	assert.Empty(t, w.tree(t, spy.TestSpace).Placements())
}

func TestWriter_PlaceAndDropRefuseAWorkingThread(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, spy.TestSpace, "home", spy.NoParent, "home", 0)
	require.NoError(t, err)
	_, err = w.writer.Create(ctx, spy.TestSpace, "away", spy.NoParent, "away", 0)
	require.NoError(t, err)
	thread := domainthread.ID("t1")
	require.NoError(t, w.writer.Place(ctx, spy.TestSpace, thread, folder.Placement{Folder: "home"}, spy.WorkingSet{}))
	working := spy.WorkingSet{thread: true}

	moved := w.writer.Place(ctx, spy.TestSpace, thread, folder.Placement{Folder: "away"}, working)
	dropped := w.writer.Drop(ctx, spy.TestSpace, thread, working)

	require.Error(t, moved)
	require.Error(t, dropped)
	placed, found := w.tree(t, spy.TestSpace).Placement(thread)
	require.True(t, found)
	assert.Equal(t, "home", placed.Folder)
}

func TestWriter_DropOfAnUnplacedThreadWritesNothingToAForgottenSpace(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, spy.TestSpace, "own", "key")
	require.NoError(t, w.writer.Forget(ctx, spy.TestSpace))

	require.NoError(t, w.writer.Drop(ctx, spy.TestSpace, domainthread.ID("gone"), spy.WorkingSet{}))

	held, err := w.rows.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	assert.Zero(t, held.Rev)
}
