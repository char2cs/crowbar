package tree_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
)

type orderCase struct {
	name  string
	files []string
	dirs  []string
	want  []string
}

func runOrderCase(
	t *testing.T,
	tc orderCase,
) {
	t.Helper()
	root := t.TempDir()
	for _, f := range tc.files {
		writeFile(t, filepath.Join(root, f))
	}
	for _, d := range tc.dirs {
		require.NoError(t, os.MkdirAll(filepath.Join(root, d), 0o700))
	}

	nodes, err := tree.List(root, "")
	require.NoError(t, err)

	assert.Equal(t, tc.want, listedNames(nodes))
}

func TestList_DirectoriesFirstThenByName(t *testing.T) {
	cases := []orderCase{
		{
			name:  "directories sort before files, each group by name",
			files: []string{"z.txt", "a.txt"},
			dirs:  []string{"m-dir", "a-dir"},
			want:  []string{"a-dir", "m-dir", "a.txt", "z.txt"},
		},
		{
			name:  "hidden names are listed like any other",
			files: []string{".gitignore", "a.txt"},
			want:  []string{".gitignore", "a.txt"},
		},
		{
			name: "empty directory yields no nodes",
			want: []string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runOrderCase(t, tc)
		})
	}
}
