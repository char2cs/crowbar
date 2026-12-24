package blob_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
)

type holding struct {
	used bool
	fail error
}

func (h *holding) holds(
	_ context.Context,
	refs []string,
) (
	held map[string]bool,
	err error,
) {
	held = map[string]bool{}
	for _, ref := range refs {
		held[ref] = h.used
	}
	return held, h.fail
}

func isNestedDir(
	root string,
	path string,
	d os.DirEntry,
	err error,
) bool {
	return err == nil && d.IsDir() && path != root
}

func TestCollect_RemovesABlobNoRowNames(t *testing.T) {
	held := &holding{used: true}
	s, err := blob.Open(filepath.Join(t.TempDir(), "content"), (&holding{}).holds, held.holds)
	require.NoError(t, err)
	ref, err := s.Put([]byte("tool output"))
	require.NoError(t, err)

	require.NoError(t, s.Collect(t.Context(), ref))
	_, err = s.Get(ref)
	require.NoError(t, err, "a blob a row names is kept")

	held.used = false
	require.NoError(t, s.Collect(t.Context(), ref))
	_, err = s.Get(ref)
	require.ErrorIs(t, err, blob.ErrNotFound)
	assert.NoError(t, s.Collect(t.Context(), ref), "a missing blob is a no-op")
}

func TestCollect_KeepsBytesWrittenAgainWhileItWasDeciding(t *testing.T) {
	entered, decide := make(chan struct{}), make(chan struct{})
	paused := func(
		context.Context,
		[]string,
	) (
		map[string]bool,
		error,
	) {
		entered <- struct{}{}
		<-decide
		return nil, nil
	}
	s, err := blob.Open(filepath.Join(t.TempDir(), "content"), paused)
	require.NoError(t, err)
	ref, err := s.Put([]byte("same bytes"))
	require.NoError(t, err)
	collected, written := make(chan error, 1), make(chan error, 1)
	go func() { collected <- s.Collect(context.Background(), ref) }()
	<-entered
	go func() {
		release := s.Naming()
		defer release()
		_, err := s.Put([]byte("same bytes"))
		written <- err
	}()

	decide <- struct{}{}

	require.NoError(t, <-collected)
	require.NoError(t, <-written)
	_, err = s.Get(ref)
	assert.NoError(t, err)
}

func TestCollect_LeavesNoEmptyShardBehind(t *testing.T) {
	root := filepath.Join(t.TempDir(), "content")
	s, err := blob.Open(root)
	require.NoError(t, err)
	gone, err := s.Put([]byte("collected"))
	require.NoError(t, err)
	kept, err := s.Put([]byte("kept"))
	require.NoError(t, err)

	require.NoError(t, s.Collect(t.Context(), gone))

	var dirs []string
	require.NoError(t, filepath.WalkDir(root, func(
		path string,
		d os.DirEntry,
		err error,
	) error {
		if isNestedDir(root, path, d, err) {
			dirs = append(dirs, path)
		}
		return err
	}))
	assert.Len(t, dirs, 2, "only the kept blob's two shard levels remain: %v", dirs)
	_, err = s.Get(kept)
	require.NoError(t, err)
	require.NoError(t, s.Collect(t.Context(), kept))
	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	assert.Empty(t, entries, "the root stays, empty")
}

func TestCollect_IsANoOpOnAnEmptyOrMalformedRef(t *testing.T) {
	s := newStore(t)
	assert.NoError(t, s.Collect(t.Context(), ""))
	assert.NoError(t, s.Collect(t.Context(), "not-a-ref"))
}

func TestCollect_ReportsAFailedCheckAndKeepsTheBlob(t *testing.T) {
	boom := errors.New("boom")
	s, err := blob.Open(filepath.Join(t.TempDir(), "content"), (&holding{fail: boom}).holds)
	require.NoError(t, err)
	ref, err := s.Put([]byte("tool output"))
	require.NoError(t, err)

	require.ErrorIs(t, s.Collect(t.Context(), ref), boom)
	_, err = s.Get(ref)
	assert.NoError(t, err)
}

func TestCollect_ReportsABlobItCannotDelete(t *testing.T) {
	s, ref := unreadableBlob(t)

	assert.Error(t, s.Collect(t.Context(), ref))
}

func TestNaming_HoldsCollectionOffUntilReleased(t *testing.T) {
	s := newStore(t)
	ref, err := s.Put([]byte("naming"))
	require.NoError(t, err)

	release := s.Naming()
	done := make(chan error, 1)
	go func() { done <- s.Collect(context.Background(), ref) }()
	select {
	case err := <-done:
		t.Fatalf("collection ran while naming was held: %v", err)
	default:
	}
	release()

	require.NoError(t, <-done)
	_, err = s.Get(ref)
	assert.ErrorIs(t, err, blob.ErrNotFound)
}
