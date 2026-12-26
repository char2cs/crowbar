package blob_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
)

func TestPut_RoundTripsAPayload(t *testing.T) {
	s := newStore(t)

	ref, err := s.Put([]byte("tool output"))
	require.NoError(t, err)
	require.NotEmpty(t, ref)

	got, err := s.Get(ref)
	require.NoError(t, err)
	assert.Equal(t, "tool output", string(got))
}

func TestPut_IsContentAddressedSoIdenticalPayloadsStoreOnce(t *testing.T) {
	s := newStore(t)

	first, err := s.Put([]byte("same bytes"))
	require.NoError(t, err)
	second, err := s.Put([]byte("same bytes"))
	require.NoError(t, err)

	assert.Equal(t, first, second)

	sum := sha256.Sum256([]byte("same bytes"))
	assert.Equal(t, blob.RefPrefix+hex.EncodeToString(sum[:]), first)
}

func TestPut_DifferentPayloadsGetDifferentRefs(t *testing.T) {
	s := newStore(t)

	a, err := s.Put([]byte("one"))
	require.NoError(t, err)
	b, err := s.Put([]byte("two"))
	require.NoError(t, err)

	assert.NotEqual(t, a, b)
}

func TestPut_EmptyPayloadHasNoRef(t *testing.T) {
	s := newStore(t)

	ref, err := s.Put(nil)

	require.NoError(t, err)
	assert.Empty(t, ref)
}

func TestPut_TruncatesBeyondTheCeilingAndSaysSo(t *testing.T) {
	s := newStore(t)
	huge := []byte(strings.Repeat("x", blob.MaxPayloadBytes+4096))

	ref, err := s.Put(huge)
	require.NoError(t, err)

	got, err := s.Get(ref)
	require.NoError(t, err)
	assert.Less(t, len(got), len(huge))
	assert.Contains(t, string(got), "truncated")
}

func TestPut_FansOutSoNoSingleDirectoryGrowsUnbounded(t *testing.T) {
	root := filepath.Join(t.TempDir(), "content")
	s, err := blob.Open(root)
	require.NoError(t, err)

	ref, err := s.Put([]byte("payload"))
	require.NoError(t, err)

	digest := strings.TrimPrefix(ref, blob.RefPrefix)
	path := filepath.Join(root, digest[:2], digest[2:4], digest)
	_, statErr := os.Stat(path)
	assert.NoError(t, statErr, "payloads are stored two levels deep, keyed by their digest")
}

func TestPut_ReportsAFanOutDirectoryItCannotCreate(t *testing.T) {
	root := filepath.Join(t.TempDir(), "content")
	s, err := blob.Open(root)
	require.NoError(t, err)
	sum := sha256.Sum256([]byte("payload"))
	require.NoError(t, os.WriteFile(filepath.Join(root, hex.EncodeToString(sum[:])[:2]), nil, 0o600))

	_, err = s.Put([]byte("payload"))

	assert.Error(t, err)
}
