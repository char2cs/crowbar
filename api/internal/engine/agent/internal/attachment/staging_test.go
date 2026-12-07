package attachment_test

import (
	"bytes"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
)

func begun(
	t *testing.T,
	size int64,
) (
	home string,
	svc *attachment.Service,
) {
	t.Helper()
	home = t.TempDir()
	svc = attachment.New(dirsIn(home))
	_, err := svc.Begin(threadID, uploadID, "a.bin", size)
	require.NoError(t, err)
	return home, svc
}

func put(
	svc *attachment.Service,
	offset int64,
	data string,
) (
	int64,
	error,
) {
	return svc.Append(threadID, uploadID, offset, bytes.NewReader([]byte(data)))
}

func TestStaging_ChunksAssembleIntoTheStoredAttachment(t *testing.T) {
	home := t.TempDir()
	svc := attachment.New(dirsIn(home))
	data := pngBytes()
	size := int64(len(data))
	_, err := svc.Begin(threadID, uploadID, "photo.png", size)
	require.NoError(t, err)
	_, err = svc.Append(threadID, uploadID, 0, bytes.NewReader(data[:10]))
	require.NoError(t, err)
	_, err = svc.Append(threadID, uploadID, 10, bytes.NewReader(data[10:]))
	require.NoError(t, err)

	stored, err := svc.Complete(threadID, uploadID, "photo.png", size)
	require.NoError(t, err)
	assert.Equal(t, attachment.StoredAttachment{
		Ref:         "threads/t1/attachments/ab12-photo.png",
		FileName:    "ab12-photo.png",
		Size:        len(data),
		ContentType: "image/png",
	}, stored)
	got, _, err := svc.Get(threadID, stored.FileName)
	require.NoError(t, err)
	assert.Equal(t, data, got)
	assert.NoFileExists(t, partPath(home))
}

func TestStaging_ResendsGapsAndResumes(t *testing.T) {
	_, svc := begun(t, 8)
	_, err := put(svc, 4, "abcd")
	require.ErrorIs(t, err, problem.ErrConflict, "a gap")
	for range 2 {
		received, err := put(svc, 0, "abcd")
		require.NoError(t, err)
		assert.EqualValues(t, 4, received, "a resent chunk is a no-op")
	}
	_, err = put(svc, 2, "cdef")
	require.ErrorIs(t, err, problem.ErrConflict, "a chunk straddling the end")
	received, err := svc.Begin(threadID, uploadID, "a.bin", 8)
	require.NoError(t, err)
	assert.EqualValues(t, 4, received, "begin again reports what was received")
	_, err = svc.Complete(threadID, uploadID, "a.bin", 8)
	require.ErrorIs(t, err, problem.ErrConflict, "a short upload")
}

func TestStaging_Refuses(t *testing.T) {
	svc := attachment.New(dirsIn(t.TempDir()))
	_, err := svc.Begin(threadID, uploadID, "a.bin", attachment.MaxBytes+1)
	require.ErrorIs(t, err, attachment.ErrTooLarge)
	_, err = svc.Begin(threadID, uploadID, "a.bin", -1)
	require.ErrorIs(t, err, attachment.ErrTooLarge)
	_, err = svc.Begin(threadID, "../escape", "a.bin", 1)
	require.ErrorIs(t, err, problem.ErrInvalidArgument)
	_, err = svc.Begin(threadID, uploadID, "", 1)
	require.ErrorIs(t, err, problem.ErrInvalidArgument)
	_, err = svc.Append(threadID, "../escape", 0, bytes.NewReader(nil))
	require.ErrorIs(t, err, problem.ErrInvalidArgument)
	_, err = svc.Complete(threadID, "../escape", "a.bin", 1)
	require.ErrorIs(t, err, problem.ErrInvalidArgument)
	_, err = svc.Complete(threadID, uploadID, "", 1)
	require.ErrorIs(t, err, problem.ErrInvalidArgument)
	require.ErrorIs(t, svc.Abort(threadID, "../escape"), problem.ErrInvalidArgument)
	_, err = put(svc, 0, "x")
	require.ErrorIs(t, err, attachment.ErrNotFound, "no begin")
}

func TestStaging_AppendRefusesWhatCannotFit(t *testing.T) {
	_, svc := begun(t, attachment.MaxBytes)
	_, err := svc.Append(threadID, uploadID, 0, bytes.NewReader(make([]byte, attachment.MaxBytes+1)))
	require.ErrorIs(t, err, attachment.ErrTooLarge)
	_, err = svc.Append(threadID, uploadID, -1, bytes.NewReader([]byte("x")))
	require.ErrorIs(t, err, attachment.ErrTooLarge)
}

func TestStaging_CompleteWithoutAnythingIsNotFound(t *testing.T) {
	svc := attachment.New(dirsIn(t.TempDir()))
	_, err := svc.Complete(threadID, uploadID, "a.bin", 1)
	require.ErrorIs(t, err, attachment.ErrNotFound)
	_, svc = begun(t, 1)
	_, err = svc.Complete(threadID, "other", "a.bin", 1)
	require.ErrorIs(t, err, attachment.ErrNotFound)
}

func TestStaging_BeginSweepsStalePartsOnlyAndAbortIsRepeatable(t *testing.T) {
	home := t.TempDir()
	svc := attachment.New(dirsIn(home))
	for _, id := range []string{"old1", "new1"} {
		_, err := svc.Begin(threadID, id, "a.bin", 4)
		require.NoError(t, err)
	}
	stale := time.Now().Add(-48 * time.Hour)
	oldPart := partPathFor(home, "old1")
	require.NoError(t, os.Chtimes(oldPart, stale, stale))
	_, err := svc.Begin(threadID, "new2", "a.bin", 4)
	require.NoError(t, err)
	assert.NoFileExists(t, oldPart)
	assert.FileExists(t, partPathFor(home, "new1"))
	for range 2 {
		require.NoError(t, svc.Abort(threadID, "new1"))
	}
	assert.NoFileExists(t, partPathFor(home, "new1"))
}

func TestStaging_AbortOfAnUnknownThreadIsNothingToDo(t *testing.T) {
	require.NoError(t, attachment.New(dirsIn(t.TempDir())).Abort("nothread", uploadID))
}

func TestStaging_CompleteAfterALostReplyReturnsTheStoredAttachment(t *testing.T) {
	svc := attachment.New(dirsIn(t.TempDir()))
	data := pngBytes()
	size := int64(len(data))
	_, err := svc.Begin(threadID, uploadID, "photo.png", size)
	require.NoError(t, err)
	_, err = svc.Append(threadID, uploadID, 0, bytes.NewReader(data))
	require.NoError(t, err)
	first, err := svc.Complete(threadID, uploadID, "photo.png", size)
	require.NoError(t, err)

	received, err := svc.Begin(threadID, uploadID, "photo.png", size)
	require.NoError(t, err)
	assert.Equal(t, size, received)
	again, err := svc.Complete(threadID, uploadID, "photo.png", size)
	require.NoError(t, err)
	assert.Equal(t, first, again)
}

func TestStaging_CompleteNeverOverwritesAStoredAttachment(t *testing.T) {
	svc := attachment.New(dirsIn(t.TempDir()))
	_, err := svc.Upload(threadID, uploadID, "a.bin", []byte("old"))
	require.NoError(t, err)
	_, err = svc.Begin(threadID, uploadID, "a.bin", 5)
	require.ErrorIs(t, err, problem.ErrConflict)
	_, err = svc.Complete(threadID, uploadID, "a.bin", 5)
	require.ErrorIs(t, err, problem.ErrConflict)
}

func raceChunks(
	t *testing.T,
) {
	t.Helper()
	home, svc := begun(t, 8)
	var wg sync.WaitGroup
	for _, chunk := range []string{"aaaa", "bbbbbbbb"} {
		wg.Go(func() { _, _ = put(svc, 0, chunk) })
	}
	wg.Wait()
	got, err := os.ReadFile(partPath(home))
	require.NoError(t, err)
	require.Contains(t, []string{"aaaa", "bbbbbbbb"}, string(got))
}

func TestStaging_OverlappingChunksNeverInterleave(t *testing.T) {
	for range 100 {
		raceChunks(t)
	}
}
