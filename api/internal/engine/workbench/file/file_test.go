package file_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

func TestDefaultExcludeNames(t *testing.T) {
	assert.ElementsMatch(t, []string{".git", ".svn", ".hg", "CVS", ".DS_Store"}, file.DefaultExcludeNames())
}

func TestCanonical_ResolvesExistingAncestor(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.Mkdir(filepath.Join(root, "real"), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "link")))

	cases := []struct {
		name string
		path string
		want string
	}{
		{"existing link resolves", filepath.Join(root, "link"), filepath.Join(root, "real")},
		{"missing tail keeps its name", filepath.Join(root, "link", "missing.txt"), filepath.Join(root, "real", "missing.txt")},
		{"unclean path is cleaned", filepath.Join(root, "real", ".", "..", "real"), filepath.Join(root, "real")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, file.Canonical(tc.path))
		})
	}
}

func TestLocate_ReportsRootsContainingPath(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "sub"), 0o755))
	other := t.TempDir()

	cases := []struct {
		name  string
		path  string
		roots []string
		hits  []int
	}{
		{"path under the root", filepath.Join(root, "sub"), []string{root}, []int{0}},
		{"path under a later root", filepath.Join(root, "sub"), []string{other, root}, []int{1}},
		{"path outside every root", other, []string{root}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hits, _ := file.Locate(tc.path, tc.roots)
			assert.Equal(t, tc.hits, hits)
		})
	}
}
