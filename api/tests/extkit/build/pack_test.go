package build_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/build"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
)

func TestPack(t *testing.T) {
	stage := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(stage, "tools"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(stage, "extension.wasm"), []byte("wasm"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(stage, "tools", "a.schema.json"), []byte("{}"), 0o600))
	source := fixture.WriteManifest(t, t.TempDir(), "id: sample\nversion: 1.0.0\nfiles:\n  stale: 00\ngrants:\n  - mcp\n")

	path, err := build.Pack(source, stage, filepath.Join(t.TempDir(), "out"))
	require.NoError(t, err)
	require.Equal(t, "sample-1.0.0.crowbar-ext", filepath.Base(path))

	sum := sha256.Sum256([]byte("wasm"))
	toolSum := sha256.Sum256([]byte("{}"))
	entries := fixture.ReadArchive(t, path)
	require.Equal(t, "wasm", entries["extension.wasm"])
	require.Equal(t,
		"id: sample\nversion: 1.0.0\ngrants:\n  - mcp\nfiles:\n  extension.wasm: "+hex.EncodeToString(sum[:])+
			"\n  tools/a.schema.json: "+hex.EncodeToString(toolSum[:])+"\n",
		entries["crowbar.extension.yaml"])
}

func TestPackIsReproducible(t *testing.T) {
	stage := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(stage, "extension.wasm"), []byte("wasm"), 0o600))
	source := fixture.WriteManifest(t, t.TempDir(), "id: sample\nversion: 1.0.0")
	out := t.TempDir()
	first, err := build.Pack(source, stage, out)
	require.NoError(t, err)
	before, err := os.ReadFile(first)
	require.NoError(t, err)
	second, err := build.Pack(source, stage, out)
	require.NoError(t, err)
	after, err := os.ReadFile(second)
	require.NoError(t, err)
	require.Equal(t, before, after)
}

func TestPackRefusesMissingManifest(t *testing.T) {
	_, err := build.Pack(filepath.Join(t.TempDir(), "gone.yaml"), t.TempDir(), t.TempDir())
	require.ErrorIs(t, err, os.ErrNotExist)
}
