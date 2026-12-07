package command_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
)

func digestOf(
	image []byte,
) string {
	return strings.TrimPrefix(command.IconRef(image), "image:")
}

func TestWriter_PutIconKeepsTheCurrentImageAndCollectsTheReplacedOne(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, testSpace, "own", "key")
	owner := extensionOwner(t, gitOwner)
	first := []byte("first image")
	second := []byte("second image")

	tree, err := w.writer.PutIcon(ctx, testSpace, owner, "own", first)
	require.NoError(t, err)
	stored, _ := tree.Folder("own")
	assert.Equal(t, command.IconRef(first), stored.Style.Icon)
	kept, err := w.blobs.Get(blob.RefPrefix + digestOf(first))
	require.NoError(t, err)
	assert.Equal(t, first, kept)

	_, err = w.writer.PutIcon(ctx, testSpace, owner, "own", second)
	require.NoError(t, err)

	_, err = w.blobs.Get(blob.RefPrefix + digestOf(first))
	require.ErrorIs(t, err, blob.ErrNotFound)
	_, err = w.blobs.Get(blob.RefPrefix + digestOf(second))
	assert.NoError(t, err)
}
