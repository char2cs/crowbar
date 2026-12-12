package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
)

func TestWriter_StoreIconKeepsTheImageUnderItsReference(t *testing.T) {
	w := openWriter(t)
	image := []byte("an image")

	ref, err := w.writer.StoreIcon(image)

	require.NoError(t, err)
	assert.Equal(t, command.IconRef(image), ref)
	kept, err := w.blobs.Get(blob.RefPrefix + digestOf(image))
	require.NoError(t, err)
	assert.Equal(t, image, kept)
}

func TestWriter_StoreIconRefusesNoBytes(t *testing.T) {
	w := openWriter(t)

	ref, err := w.writer.StoreIcon(nil)

	require.ErrorIs(t, err, command.ErrEmptyImage)
	assert.Empty(t, ref)
}
