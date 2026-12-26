package compilecache_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/compilecache"
)

const runtimeVersion = "wacogo-1"

func keyOf(seed string) string {
	sum := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(sum[:])
}

type getCase struct {
	name    string
	version string
	corrupt func(dir string) error
	wantHit bool
	gone    bool
}

func TestCacheGet(t *testing.T) {
	code := []byte("compiled component bytes")
	key := keyOf("wasm")

	tests := []getCase{
		{name: "intact entry", version: runtimeVersion, wantHit: true},
		{
			name:    "wrong runtime version",
			version: "wacogo-2",
			gone:    true,
		},
		{
			name:    "truncated entry",
			version: runtimeVersion,
			corrupt: func(dir string) error {
				return os.WriteFile(filepath.Join(dir, key), code[:5], 0o600)
			},
			gone: true,
		},
		{
			name:    "bit flipped entry",
			version: runtimeVersion,
			corrupt: func(dir string) error {
				flipped := append([]byte(nil), code...)
				flipped[3] ^= 0x01
				return os.WriteFile(filepath.Join(dir, key), flipped, 0o600)
			},
			gone: true,
		},
		{
			name:    "missing entry",
			version: runtimeVersion,
			corrupt: func(dir string) error {
				return os.Remove(filepath.Join(dir, key))
			},
			gone: true,
		},
		{
			name:    "zero filled index",
			version: runtimeVersion,
			corrupt: func(dir string) error {
				return os.WriteFile(filepath.Join(dir, key+".index"), make([]byte, 64), 0o600)
			},
			gone: true,
		},
		{
			name:    "garbled index",
			version: runtimeVersion,
			corrupt: func(dir string) error {
				return os.WriteFile(filepath.Join(dir, key+".index"), []byte("{"), 0o600)
			},
			gone: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runGetCase(t, key, code, tt)
		})
	}
}

func runGetCase(
	t *testing.T,
	key string,
	code []byte,
	tt getCase,
) {
	t.Helper()
	dir := t.TempDir()
	cache := compilecache.New(dir)
	require.NoError(t, cache.Put(key, runtimeVersion, code))
	if tt.corrupt != nil {
		require.NoError(t, tt.corrupt(dir))
	}

	got, hit, err := cache.Get(key, tt.version)

	require.NoError(t, err)
	require.Equal(t, tt.wantHit, hit)
	if tt.wantHit {
		require.Equal(t, code, got)
	}
	if tt.gone {
		require.NoFileExists(t, filepath.Join(dir, key))
		require.NoFileExists(t, filepath.Join(dir, key+".index"))
	}
}

func TestCacheGetMissingIsMiss(t *testing.T) {
	cache := compilecache.New(filepath.Join(t.TempDir(), "absent"))

	got, hit, err := cache.Get(keyOf("none"), runtimeVersion)

	require.NoError(t, err)
	require.False(t, hit)
	require.Nil(t, got)
}

func TestCachePutReplacesEntry(t *testing.T) {
	cache := compilecache.New(t.TempDir())
	key := keyOf("wasm")
	require.NoError(t, cache.Put(key, "wacogo-1", []byte("old")))
	require.NoError(t, cache.Put(key, "wacogo-2", []byte("new")))

	got, hit, err := cache.Get(key, "wacogo-2")

	require.NoError(t, err)
	require.True(t, hit)
	require.Equal(t, []byte("new"), got)
}

func TestCachePutLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	key := keyOf("wasm")
	require.NoError(t, compilecache.New(dir).Put(key, runtimeVersion, []byte("x")))

	entries, err := os.ReadDir(dir)

	require.NoError(t, err)
	require.Len(t, entries, 2)
}

func TestCacheRejectsInvalidKey(t *testing.T) {
	cache := compilecache.New(t.TempDir())
	keys := []string{"", "short", "../" + keyOf("x")[3:], keyOf("x")[:63] + "z"}
	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			require.ErrorIs(t, cache.Put(key, runtimeVersion, nil), compilecache.ErrInvalidKey)
			_, hit, err := cache.Get(key, runtimeVersion)
			require.ErrorIs(t, err, compilecache.ErrInvalidKey)
			require.False(t, hit)
		})
	}
}

func seededCache(
	t *testing.T,
	seeds []string,
) (
	cache compilecache.Cache,
) {
	t.Helper()
	cache = compilecache.New(t.TempDir())
	for _, seed := range seeds {
		require.NoError(t, cache.Put(keyOf(seed), runtimeVersion, []byte(seed)))
	}
	return cache
}

func TestCacheEntries(t *testing.T) {
	tests := []struct {
		name string
		seed []string
		want int
	}{
		{name: "empty dir"},
		{name: "one entry", seed: []string{"a"}, want: 1},
		{name: "two entries", seed: []string{"a", "b"}, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := seededCache(t, tt.seed)

			got, err := cache.Entries()

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestCacheEntriesMissingDirIsEmpty(t *testing.T) {
	got, err := compilecache.New(filepath.Join(t.TempDir(), "absent")).Entries()

	require.NoError(t, err)
	require.Zero(t, got)
}

func TestCacheEntriesUnreadableDirFails(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	_, err := compilecache.New(file).Entries()

	require.Error(t, err)
}

func BenchmarkCacheGetWarm(b *testing.B) {
	cache := compilecache.New(b.TempDir())
	key := keyOf("wasm")
	require.NoError(b, cache.Put(key, runtimeVersion, make([]byte, 1<<20)))
	b.ReportAllocs()
	for b.Loop() {
		_, hit, err := cache.Get(key, runtimeVersion)
		if err != nil || !hit {
			b.Fatal("warm get missed")
		}
	}
}
