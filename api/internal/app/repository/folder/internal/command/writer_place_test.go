package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestWriter_PlaceIsIdempotentAndDropRemovesTheRow(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, testSpace, "home", noParent, "home", 0)
	require.NoError(t, err)
	at := folder.Placement{Folder: "home"}

	require.NoError(t, w.writer.Place(ctx, testSpace, domain.ThreadID("t1"), at, workingSet{}))
	require.NoError(t, w.writer.Place(ctx, testSpace, domain.ThreadID("t1"), at, workingSet{}))

	placed, found := w.tree(t, testSpace).Placement("t1")
	require.True(t, found)
	assert.Equal(t, "home", placed.Folder)
	assert.Equal(t, []string{"t1"}, orders(w.tree(t, testSpace), "home"))

	require.NoError(t, w.writer.Drop(ctx, testSpace, domain.ThreadID("t1"), workingSet{}))

	assert.Empty(t, w.tree(t, testSpace).Placements())
}

func TestWriter_PlaceAndDropRefuseAWorkingThread(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Create(ctx, testSpace, "home", noParent, "home", 0)
	require.NoError(t, err)
	_, err = w.writer.Create(ctx, testSpace, "away", noParent, "away", 0)
	require.NoError(t, err)
	thread := domain.ThreadID("t1")
	require.NoError(t, w.writer.Place(ctx, testSpace, thread, folder.Placement{Folder: "home"}, workingSet{}))
	working := workingSet{thread: true}

	moved := w.writer.Place(ctx, testSpace, thread, folder.Placement{Folder: "away"}, working)
	dropped := w.writer.Drop(ctx, testSpace, thread, working)

	require.Error(t, moved)
	require.Error(t, dropped)
	placed, found := w.tree(t, testSpace).Placement(thread)
	require.True(t, found)
	assert.Equal(t, "home", placed.Folder)
}

func TestWriter_DropOfAnUnplacedThreadWritesNothingToAForgottenSpace(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, testSpace, "own", "key")
	require.NoError(t, w.writer.Forget(ctx, testSpace))

	require.NoError(t, w.writer.Drop(ctx, testSpace, domain.ThreadID("gone"), workingSet{}))

	held, err := w.rows.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Zero(t, held.Rev)
}
