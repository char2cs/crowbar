package version_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
)

type testRebuildableExtractCase struct {
	name   string
	damage func(
		t *testing.T,
		dir string,
	)
	kept bool
}

func TestRebuildableExtract(t *testing.T) {
	tests := []testRebuildableExtractCase{
		{name: "intact", damage: func(
			*testing.T,
			string,
		) {
		}, kept: true},
		{name: "truncated member", damage: func(
			t *testing.T,
			dir string,
		) {
			t.Helper()
			require.NoError(t, os.Truncate(filepath.Join(dir, "ui", "index.html"), 0))
		}},
		{name: "deleted member", damage: func(
			t *testing.T,
			dir string,
		) {
			t.Helper()
			require.NoError(t, os.Remove(filepath.Join(dir, layout.ManifestName)))
		}},
		{name: "added member", damage: func(
			t *testing.T,
			dir string,
		) {
			t.Helper()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "extra"), []byte("x"), layout.FileMode))
		}},
		{name: "half written partial inside", damage: func(
			t *testing.T,
			dir string,
		) {
			t.Helper()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, ".unpack-x"), layout.DirMode))
			require.NoError(t, os.WriteFile(filepath.Join(dir, ".unpack-x", "half"), []byte("h"), layout.FileMode))
		}},
		{name: "whole version gone", damage: func(
			t *testing.T,
			dir string,
		) {
			t.Helper()
			require.NoError(t, os.RemoveAll(dir))
		}},
		{name: "a file where the version belongs", damage: func(
			t *testing.T,
			dir string,
		) {
			t.Helper()
			require.NoError(t, os.RemoveAll(dir))
			require.NoError(t, os.WriteFile(dir, nil, layout.FileMode))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testRebuildableExtractCase) run(
	t *testing.T,
) {
	home := t.TempDir()
	versions := version.NewRebuildable(home)
	files := map[string][]byte{layout.ManifestName: []byte("m"), "ui/index.html": []byte("<html>")}
	releaseOf(t, versions, "1.0.0", files)
	dir := versions.Extraction.VersionDir("demo", "1.0.0")
	tt.damage(t, dir)
	before, _ := os.Stat(dir)

	created, err := versions.Extraction.Extract("demo", "1.0.0", files)

	require.NoError(t, err)
	assert.Empty(t, created)
	assert.Equal(t, files, contentsOf(t, dir))
	current, err := versions.Catalog.Current("demo")
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", current)
	siblings, err := os.ReadDir(filepath.Dir(dir))
	require.NoError(t, err)
	assert.Len(t, siblings, 2)
	if !tt.kept {
		return
	}
	after, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, os.SameFile(before, after))
}

func TestRebuildableExtractReportsWhatItCreated(t *testing.T) {
	versions := version.NewRebuildable(t.TempDir())

	created, err := versions.Extraction.Extract("demo", "1.0.0", map[string][]byte{layout.ManifestName: []byte("m")})

	require.NoError(t, err)
	assert.Equal(t, versions.Extraction.VersionDir("demo", "1.0.0"), created)
}

func contentsOf(
	t *testing.T,
	dir string,
) (
	files map[string][]byte,
) {
	t.Helper()
	files = map[string][]byte{}
	require.NoError(t, fs.WalkDir(os.DirFS(dir), ".", func(
		name string,
		entry fs.DirEntry,
		err error,
	) error {
		if err != nil || entry.IsDir() {
			return err
		}
		files[name], err = os.ReadFile(filepath.Join(dir, name))
		return err
	}))
	return files
}
