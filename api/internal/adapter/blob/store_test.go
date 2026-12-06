package blob_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
)

func alwaysInUse(
	string,
) (
	bool,
	error,
) {
	return true, nil
}

func neverInUse(
	string,
) (
	bool,
	error,
) {
	return false, nil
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
	s := newStore(t)
	ref, err := s.Put([]byte("tool output"))
	require.NoError(t, err)

	require.NoError(t, s.Collect(ref, alwaysInUse))
	_, err = s.Get(ref)
	require.NoError(t, err, "a blob a row names is kept")

	require.NoError(t, s.Collect(ref, neverInUse))
	_, err = s.Get(ref)
	require.ErrorIs(t, err, blob.ErrNotFound)
	assert.NoError(t, s.Collect(ref, neverInUse), "a missing blob is a no-op")
}

func TestCollect_LeavesNoEmptyShardBehind(t *testing.T) {
	root := filepath.Join(t.TempDir(), "content")
	s, err := blob.Open(root)
	require.NoError(t, err)
	gone, err := s.Put([]byte("collected"))
	require.NoError(t, err)
	kept, err := s.Put([]byte("kept"))
	require.NoError(t, err)

	require.NoError(t, s.Collect(gone, neverInUse))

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
	require.NoError(t, s.Collect(kept, neverInUse))
	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	assert.Empty(t, entries, "the root stays, empty")
}

func TestCollect_IsANoOpOnAnEmptyOrMalformedRef(t *testing.T) {
	s := newStore(t)
	assert.NoError(t, s.Collect("", neverInUse))
	assert.NoError(t, s.Collect("not-a-ref", neverInUse))
}

func TestCollect_ReportsAFailedCheckAndKeepsTheBlob(t *testing.T) {
	s := newStore(t)
	ref, err := s.Put([]byte("tool output"))
	require.NoError(t, err)

	boom := errors.New("boom")
	failing := func(
		string,
	) (
		bool,
		error,
	) {
		return false, boom
	}
	require.ErrorIs(t, s.Collect(ref, failing), boom)
	_, err = s.Get(ref)
	assert.NoError(t, err)
}

func TestCollect_ReportsABlobItCannotDelete(t *testing.T) {
	s, ref := unreadableBlob(t)

	assert.Error(t, s.Collect(ref, neverInUse))
}

func TestNaming_HoldsCollectionOffUntilReleased(t *testing.T) {
	s := newStore(t)
	ref, err := s.Put([]byte("naming"))
	require.NoError(t, err)

	release := s.Naming()
	done := make(chan error, 1)
	go func() { done <- s.Collect(ref, neverInUse) }()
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
