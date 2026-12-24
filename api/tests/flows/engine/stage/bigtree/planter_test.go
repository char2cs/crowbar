package bigtree_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/stage/bigtree"
)

type census struct {
	folders  int
	files    int
	ignores  int
	patterns int
}

func take(
	t *testing.T,
	dir string,
) (
	found census,
) {
	t.Helper()
	require.NoError(t, fs.WalkDir(os.DirFS(dir), ".", func(
		path string,
		entry fs.DirEntry,
		err error,
	) error {
		require.NoError(t, err)
		found.count(t, filepath.Join(dir, path), entry)
		return nil
	}))
	found.folders--
	return found
}

func (c *census) count(
	t *testing.T,
	at string,
	entry fs.DirEntry,
) {
	t.Helper()
	if entry.IsDir() {
		c.folders++
		return
	}
	c.files++
	if entry.Name() == ".gitignore" {
		c.ignores++
		c.patterns += lines(t, at)
	}
}

func lines(
	t *testing.T,
	file string,
) (
	count int,
) {
	t.Helper()
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	return strings.Count(string(content), "\n")
}

func TestPlantMakesTheShape(t *testing.T) {
	cases := []struct {
		name  string
		shape bigtree.Shape
		want  census
	}{
		{name: "nothing", shape: bigtree.Shape{}, want: census{files: 1, ignores: 1, patterns: 83}},
		{name: "large", shape: bigtree.Shape{Folders: 1100, Files: 2200}, want: census{folders: 1100, files: 2200, ignores: 11, patterns: 93}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()

			require.NoError(t, bigtree.Plant(dir, tc.shape))

			require.Equal(t, tc.want, take(t, dir))
		})
	}
}

func TestPlantUntrackedHidesOneFolderFromGit(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, bigtree.PlantUntracked(dir))

	require.FileExists(t, filepath.Join(dir, bigtree.LooseName))
	require.FileExists(t, filepath.Join(dir, bigtree.LogName))
	hidden, err := os.ReadFile(filepath.Join(dir, filepath.Dir(bigtree.HiddenName), ".gitignore"))
	require.NoError(t, err)
	require.Equal(t, "*\n", string(hidden))
}

func TestPlantReportsADirectoryItCannotWrite(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	require.Error(t, bigtree.Plant(file, bigtree.Shape{Folders: 1}))
	require.Error(t, bigtree.PlantUntracked(file))
}
