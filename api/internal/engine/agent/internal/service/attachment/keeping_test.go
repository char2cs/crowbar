package attachment_test

import (
	"path/filepath"
	"strings"
	"testing"

	stored "github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/attachment"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAttachments(
	t *testing.T,
) attachment.Attachment {
	t.Helper()
	home := t.TempDir()
	return attachment.New(attachment.Deps{Files: stored.New(func(threadID string) string {
		return filepath.Join(home, threadID)
	})})
}

func TestAttachmentsUpload_StoresTheFileForGet(t *testing.T) {
	files := newAttachments(t)

	stored, err := files.Upload("t1", "u1", "note.txt", []byte("hello"))
	require.NoError(t, err)
	data, detected, err := files.Get("t1", stored.FileName)

	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))
	assert.Contains(t, detected, "text/plain")
	assert.Equal(t, 5, stored.Size)
}

func TestAttachmentsChunkedUpload_AssemblesTheChunksOnComplete(t *testing.T) {
	files := newAttachments(t)

	received, err := files.Begin("t1", "u1", "note.txt", 4)
	require.NoError(t, err)
	assert.Zero(t, received)
	received, err = files.Append("t1", "u1", 0, strings.NewReader("abcd"))
	require.NoError(t, err)
	assert.EqualValues(t, 4, received)
	stored, err := files.Complete("t1", "u1", "note.txt", 4)
	require.NoError(t, err)
	data, _, err := files.Get("t1", stored.FileName)

	require.NoError(t, err)
	assert.Equal(t, "abcd", string(data))
}

func TestAttachmentsAbort_DropsTheStagedUpload(t *testing.T) {
	files := newAttachments(t)
	_, err := files.Begin("t1", "u1", "note.txt", 4)
	require.NoError(t, err)

	require.NoError(t, files.Abort("t1", "u1"))

	_, err = files.Complete("t1", "u1", "note.txt", 4)
	require.Error(t, err)
}
