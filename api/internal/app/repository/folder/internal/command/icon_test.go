package command_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/icon"
)

func digestOf(
	image []byte,
) string {
	return strings.TrimPrefix(icon.Ref(image), "image:")
}

func TestWriter_PutIconKeepsTheCurrentImageAndCollectsTheReplacedOne(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	w.upsertOwned(t, TestSpace, "own", "key")
	owner := ExtensionOwner(t, GitOwner)
	first := []byte("first image")
	second := []byte("second image")

	tree, err := w.writer.PutIcon(ctx, TestSpace, owner, "own", first)
	require.NoError(t, err)
	stored, _ := tree.Folder("own")
	assert.Equal(t, icon.Ref(first), stored.Style.Icon)
	kept, err := w.blobs.Get(blob.RefPrefix + digestOf(first))
	require.NoError(t, err)
	assert.Equal(t, first, kept)

	_, err = w.writer.PutIcon(ctx, TestSpace, owner, "own", second)
	require.NoError(t, err)

	_, err = w.blobs.Get(blob.RefPrefix + digestOf(first))
	require.ErrorIs(t, err, blob.ErrNotFound)
	_, err = w.blobs.Get(blob.RefPrefix + digestOf(second))
	assert.NoError(t, err)
}

func TestWriter_StoreIconKeepsTheImageUnderItsReference(t *testing.T) {
	w := openWriter(t)
	image := []byte("an image")

	ref, err := w.writer.StoreIcon(image)

	require.NoError(t, err)
	assert.Equal(t, icon.Ref(image), ref)
	kept, err := w.blobs.Get(blob.RefPrefix + digestOf(image))
	require.NoError(t, err)
	assert.Equal(t, image, kept)
}

func TestWriter_StoreIconRefusesNoBytes(t *testing.T) {
	w := openWriter(t)

	ref, err := w.writer.StoreIcon(nil)

	require.ErrorIs(t, err, icon.ErrEmptyImage)
	assert.Empty(t, ref)
}
