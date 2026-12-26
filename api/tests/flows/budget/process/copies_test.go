package process

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const source = "manifest: 1\nid: panel\nversion: 1.0.0\nwasm: extension.wasm\ncontributes:\n  handlers: [panel.ping]\n"

func packed(
	t *testing.T,
	files map[string]string,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "source.crowbar-ext")
	file, err := os.Create(filepath.Clean(path))
	require.NoError(t, err)
	archive := zip.NewWriter(file)
	for name, body := range files {
		entry, createErr := archive.Create(name)
		require.NoError(t, createErr)
		_, createErr = entry.Write([]byte(body))
		require.NoError(t, createErr)
	}
	require.NoError(t, archive.Close())
	require.NoError(t, file.Close())
	return path
}

func TestCopyPackagesMakesDistinctExtensions(t *testing.T) {
	original := packed(t, map[string]string{manifestName: source, "extension.wasm": "\x00asm", "ui/index.html": "<p>"})
	paths, err := copyPackages(original, t.TempDir(), 2)
	require.NoError(t, err)
	require.Len(t, paths, 2)
	first, err := unpack(paths[0])
	require.NoError(t, err)
	second, err := unpack(paths[1])
	require.NoError(t, err)
	require.Contains(t, string(first[manifestName]), "id: panel-1\n")
	require.Contains(t, string(first[manifestName]), "handlers: [panel-1.ping]")
	require.Contains(t, string(second[manifestName]), "id: panel-2\n")
	require.NotEqual(t, first["extension.wasm"], second["extension.wasm"])
	require.Equal(t, "<p>", string(first["ui/index.html"]))
}

func TestCopyPackagesRefusals(t *testing.T) {
	_, err := copyPackages(filepath.Join(t.TempDir(), "absent"), t.TempDir(), 1)
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = copyPackages(packed(t, map[string]string{"extension.wasm": "x"}), t.TempDir(), 1)
	require.ErrorIs(t, err, errNoManifest)
}

func TestDistinctAppendsACustomSection(t *testing.T) {
	require.Equal(t, []byte("w\x00\x0d\x0bbudget-copy\x03"), distinct([]byte("w"), 3))
}
