package command_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestWriter_ForgetRemovesOnlyThatSpacesData(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	image := []byte("space icon")
	for _, space := range []string{testSpace, otherSpace} {
		w.upsertOwned(t, space, space+"-own", "key")
		require.NoError(t, w.writer.Place(ctx, space, thread.ID("t-"+space), folder.Placement{Folder: space + "-own"}, workingSet{}))
	}
	_, err := w.writer.PutIcon(ctx, testSpace, extensionOwner(t, gitOwner), testSpace+"-own", image)
	require.NoError(t, err)

	require.NoError(t, w.writer.Forget(ctx, testSpace))

	assert.Empty(t, w.tree(t, testSpace).Folders())
	assert.Empty(t, w.tree(t, testSpace).Placements())
	assert.Len(t, w.tree(t, otherSpace).Folders(), 1)
	assert.Len(t, w.tree(t, otherSpace).Placements(), 1)
	_, err = w.blobs.Get(blob.RefPrefix + digestOf(image))
	assert.ErrorIs(t, err, blob.ErrNotFound)
}

func TestWriter_ForgetOfAnUnknownSpaceSucceeds(t *testing.T) {
	assert.NoError(t, openWriter(t).writer.Forget(context.Background(), "never-existed"))
}

func TestWriter_ASpaceCanBeWrittenAgainAfterForget(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, testSpace, "own", "key")
	require.NoError(t, w.writer.Forget(ctx, testSpace))

	tree := w.upsertOwned(t, testSpace, "again", "key")

	assert.Len(t, tree.Folders(), 1)
}
