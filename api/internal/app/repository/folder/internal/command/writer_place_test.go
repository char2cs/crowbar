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

	require.NoError(t, w.writer.Place(ctx, testSpace, domain.ThreadID("t1"), at))
	require.NoError(t, w.writer.Place(ctx, testSpace, domain.ThreadID("t1"), at))

	placed, found := w.tree(t, testSpace).Placement("t1")
	require.True(t, found)
	assert.Equal(t, "home", placed.Folder)
	assert.Equal(t, []string{"t1"}, orders(w.tree(t, testSpace), "home"))

	require.NoError(t, w.writer.Drop(ctx, testSpace, domain.ThreadID("t1")))

	assert.Empty(t, w.tree(t, testSpace).Placements())
}
