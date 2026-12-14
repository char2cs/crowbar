package blob_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestGet_MissingOrMalformedRefIsNotFound(t *testing.T) {
	s := newStore(t)

	for _, ref := range []string{
		"",
		"not-a-ref",
		blob.RefPrefix + "tooshort",
		blob.RefPrefix + strings.Repeat("z", 64),
		blob.RefPrefix + strings.Repeat("a", 64),
	} {
		_, err := s.Get(ref)
		assert.ErrorIs(t, err, blob.ErrNotFound, "ref %q", ref)
	}
}

func TestGet_MissingRefIsANotFoundProblem(t *testing.T) {
	s := newStore(t)

	_, err := s.Get(blob.RefPrefix + strings.Repeat("0", 64))

	assert.ErrorIs(t, err, problem.ErrNotFound)
}

func TestGet_RefusesATraversalDisguisedAsARef(t *testing.T) {
	s := newStore(t)

	_, err := s.Get(blob.RefPrefix + "../../../../etc/passwd")

	assert.ErrorIs(t, err, blob.ErrNotFound)
}

func unreadableBlob(
	t *testing.T,
) (
	*blob.Store,
	string,
) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "content")
	s, err := blob.Open(root)
	require.NoError(t, err)
	ref, err := s.Put([]byte("tool output"))
	require.NoError(t, err)
	digest := strings.TrimPrefix(ref, blob.RefPrefix)
	path := filepath.Join(root, digest[:2], digest[2:4], digest)
	require.NoError(t, os.Remove(path))
	require.NoError(t, os.MkdirAll(filepath.Join(path, "child"), 0o700))
	return s, ref
}

func TestGet_AnUnreadableBlobIsAnErrorNotAMissingOne(t *testing.T) {
	s, ref := unreadableBlob(t)

	_, err := s.Get(ref)

	require.Error(t, err)
	assert.NotErrorIs(t, err, blob.ErrNotFound)
}
