package agent_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttachmentsUpload_StoresTheFileForGet(t *testing.T) {
	w := newWorld(t)

	stored, err := w.agent.Attachments().Upload("t1", "u1", "note.txt", []byte("hello"))
	require.NoError(t, err)
	data, detected, err := w.agent.Attachments().Get("t1", stored.FileName)

	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))
	assert.Contains(t, detected, "text/plain")
	assert.Equal(t, 5, stored.Size)
}

func TestAttachmentsChunkedUpload_AssemblesTheChunksOnComplete(t *testing.T) {
	w := newWorld(t)

	received, err := w.agent.Attachments().Begin("t1", "u1", "note.txt", 4)
	require.NoError(t, err)
	assert.Zero(t, received)
	received, err = w.agent.Attachments().Append("t1", "u1", 0, strings.NewReader("abcd"))
	require.NoError(t, err)
	assert.EqualValues(t, 4, received)
	stored, err := w.agent.Attachments().Complete("t1", "u1", "note.txt", 4)
	require.NoError(t, err)
	data, _, err := w.agent.Attachments().Get("t1", stored.FileName)

	require.NoError(t, err)
	assert.Equal(t, "abcd", string(data))
}

func TestAttachmentsAbort_DropsTheStagedUpload(t *testing.T) {
	w := newWorld(t)
	_, err := w.agent.Attachments().Begin("t1", "u1", "note.txt", 4)
	require.NoError(t, err)

	require.NoError(t, w.agent.Attachments().Abort("t1", "u1"))

	_, err = w.agent.Attachments().Complete("t1", "u1", "note.txt", 4)
	require.Error(t, err)
}
