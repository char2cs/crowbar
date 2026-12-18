package runtime_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

func TestCheck6ImportOutsideAllowedSetIsRejected(t *testing.T) {
	cases := []struct {
		name  string
		iface string
	}{
		{name: "sockets", iface: "wasi:sockets/tcp@0.2.0"},
		{name: "http", iface: "wasi:http/types@0.2.0"},
		{name: "unknown interface", iface: "acme:thing/widget@1.0.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			_, err := defaultEngine(ctx, t).Compile(ctx, componentImporting(tc.iface))
			var rejected *check.ImportError
			require.ErrorAs(t, err, &rejected)
			require.Equal(t, tc.iface, rejected.Name)
			require.ErrorIs(t, err, check.ErrNotAllowed)
		})
	}
}

func componentImporting(iface string) (wasm []byte) {
	imports := append([]byte{0x01, 0x00, byte(len(iface))}, iface...)
	imports = append(imports, 0x05, 0x00)
	wasm = append([]byte(componentMagic), 0x07, 0x03, 0x01, 0x42, 0x00)
	wasm = append(wasm, 0x0a, byte(len(imports)))
	return append(wasm, imports...)
}

func cacheEntry(
	t *testing.T,
	dir string,
	wasm []byte,
) (
	path string,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		info, infoErr := entry.Info()
		require.NoError(t, infoErr)
		isEntry := info.Mode().IsRegular() && !strings.HasSuffix(entry.Name(), indexSuffix)
		if isEntry && info.Size() == int64(len(wasm)) {
			return filepath.Join(dir, entry.Name())
		}
	}
	require.FailNow(t, "no cache entry for the compiled component")
	return ""
}

func seedCache(
	ctx context.Context,
	t *testing.T,
	dir string,
	wasm []byte,
) (
	entry string,
) {
	t.Helper()
	module, err := newEngine(ctx, t, benchConfig(dir, memory.GlobalLimit)).Compile(ctx, wasm)
	require.NoError(t, err)
	require.NoError(t, module.Close(ctx))
	return cacheEntry(t, dir, wasm)
}

func TestCheck7CompileCacheServesWarmLoads(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	wasm := mustRead(t, benchFixture)
	entry := seedCache(ctx, t, dir, wasm)
	before, err := os.Stat(entry)
	require.NoError(t, err)
	module, err := newEngine(ctx, t, benchConfig(dir, memory.GlobalLimit)).Compile(ctx, wasm)
	require.NoError(t, err)
	require.NoError(t, module.Close(ctx))
	after, err := os.Stat(entry)
	require.NoError(t, err)
	require.True(t, os.SameFile(before, after))
}

func TestCheck11CorruptCacheEntriesAreRecompiled(t *testing.T) {
	cases := []struct {
		name    string
		corrupt func([]byte) []byte
		version string
	}{
		{name: "truncated", corrupt: truncate, version: benchVersion},
		{name: "bit flipped", corrupt: flipBit, version: benchVersion},
		{name: "wrong runtime version", corrupt: unchanged, version: "newer"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			dir := t.TempDir()
			wasm := mustRead(t, benchFixture)
			entry := seedCache(ctx, t, dir, wasm)
			require.NoError(t, os.WriteFile(entry, tc.corrupt(append([]byte(nil), wasm...)), 0o600))
			config := benchConfig(dir, memory.GlobalLimit)
			config.Version = tc.version
			module, err := newEngine(ctx, t, config).Compile(ctx, wasm)
			require.NoError(t, err)
			require.NoError(t, module.Close(ctx))
			require.Equal(t, wasm, mustRead(t, entry))
		})
	}
}

func truncate(data []byte) (cut []byte) {
	return data[:len(data)/2]
}

func flipBit(data []byte) (flipped []byte) {
	data[len(data)/2] ^= 0x01
	return data
}

func unchanged(data []byte) (same []byte) {
	return data
}

func TestWacogoCompile(t *testing.T) {
	cases := []struct {
		name string
		wasm func(testing.TB) []byte
		err  bool
	}{
		{name: "fixture component", wasm: benchWasm},
		{name: "garbage bytes", wasm: func(testing.TB) []byte { return []byte("not wasm") }, err: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			engine := benchRuntime(ctx, t, t.TempDir())
			module, err := engine.Compile(ctx, tc.wasm(t))
			require.Equal(t, tc.err, err != nil)
			closeModule(ctx, t, module)
		})
	}
}

func closeModule(
	ctx context.Context,
	t *testing.T,
	module loader.Module,
) {
	t.Helper()
	if module != nil {
		require.NoError(t, module.Close(ctx))
	}
}

func TestWacogoCompileHitsCacheAcrossRuntimes(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	wasm := benchWasm(t)
	for range 2 {
		engine := benchRuntime(ctx, t, dir)
		module, err := engine.Compile(ctx, wasm)
		require.NoError(t, err)
		require.NoError(t, module.Close(ctx))
	}
}

func TestCacheEntriesCountsCompiledModules(t *testing.T) {
	ctx := context.Background()
	engine := newEngine(ctx, t, benchConfig(t.TempDir(), memory.GlobalLimit))
	before, err := engine.CacheEntries()
	require.NoError(t, err)

	module := compileFixture(ctx, t, engine, benchFixture)
	require.NoError(t, module.Close(ctx))
	after, err := engine.CacheEntries()

	require.NoError(t, err)
	require.Equal(t, 0, before)
	require.Equal(t, 1, after)
}
