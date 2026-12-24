package tree_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
)

const (
	subdirName = "subdir"
	fileName   = "file.txt"
)

func defaultExcluded() []string {
	return []string{".git", ".svn", ".hg", "CVS", ".DS_Store"}
}

type nodeCase struct {
	name     string
	dir      string
	entry    string
	wantPath string
	wantType model.FileNodeType
}

type excludeCase struct {
	name string
	dir  string
}

func writeFile(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, nil, 0o600))
}

func listedNames(
	nodes []model.FileNode,
) (
	out []string,
) {
	out = make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.Name)
	}
	return out
}

func findNode(
	t *testing.T,
	nodes []model.FileNode,
	name string,
) model.FileNode {
	t.Helper()
	for _, n := range nodes {
		if n.Name == name {
			return n
		}
	}
	require.FailNow(t, "node not listed", name)
	return model.FileNode{}
}

func runNodeCase(
	t *testing.T,
	tc nodeCase,
) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, subdirName, fileName))
	writeFile(t, filepath.Join(root, fileName))

	nodes, err := tree.List(root, tc.dir)
	require.NoError(t, err)

	node := findNode(t, nodes, tc.entry)
	assert.Equal(t, tc.wantPath, node.Path)
	assert.Equal(t, tc.wantType, node.Type)
}

func TestList_NodePathAndTypeFollowTheDirectory(t *testing.T) {
	cases := []nodeCase{
		{
			name:     "file at the root",
			dir:      "",
			entry:    fileName,
			wantPath: fileName,
			wantType: model.FileNodeTypeFile,
		},
		{
			name:     "subdirectory at the root",
			dir:      "",
			entry:    subdirName,
			wantPath: subdirName,
			wantType: model.FileNodeTypeDirectory,
		},
		{
			name:     "file below a subdirectory",
			dir:      subdirName,
			entry:    fileName,
			wantPath: filepath.Join(subdirName, fileName),
			wantType: model.FileNodeTypeFile,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runNodeCase(t, tc)
		})
	}
}

func runExcludeCase(
	t *testing.T,
	tc excludeCase,
) {
	t.Helper()
	root := t.TempDir()
	for _, name := range defaultExcluded() {
		require.NoError(t, os.MkdirAll(filepath.Join(root, subdirName, name), 0o700))
		writeFile(t, filepath.Join(root, name))
	}
	writeFile(t, filepath.Join(root, subdirName, fileName))

	nodes, err := tree.List(root, tc.dir)
	require.NoError(t, err)

	listed := listedNames(nodes)
	for _, name := range defaultExcluded() {
		assert.NotContains(t, listed, name)
	}
}

func TestList_SkipsDefaultExcludedNamesAtAnyDepth(t *testing.T) {
	cases := []excludeCase{
		{name: "at the root", dir: ""},
		{name: "in a subdirectory", dir: subdirName},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runExcludeCase(t, tc)
		})
	}
}

func TestList_RejectsPathsOutsideTheRoot(t *testing.T) {
	cases := []struct {
		name string
		dir  string
	}{
		{name: "parent traversal", dir: "../../etc"},
		{name: "absolute path", dir: "/etc"},
		{name: "mid-path escape", dir: "a/../../b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tree.List(t.TempDir(), tc.dir)
			require.ErrorIs(t, err, safepath.ErrPathEscapesWorkspace)
		})
	}
}

func TestList_MissingDirectoryFails(t *testing.T) {
	_, err := tree.List(t.TempDir(), "missing")
	require.Error(t, err)
}

func TestList_ALinkIsAFolderOnlyWhenItLeadsToOneInsideTheRoot(t *testing.T) {
	outside := t.TempDir()
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "real", "deep"), 0o700))
	writeFile(t, filepath.Join(root, fileName))
	links := map[string]string{
		"inside":        "real",
		"outside":       outside,
		"to-file":       fileName,
		"dangling":      "nowhere",
		"real/deep/up":  "../..",
		"real/deep/own": ".",
	}
	for link, target := range links {
		require.NoError(t, os.Symlink(target, filepath.Join(root, link)))
	}
	cases := []struct {
		dir  string
		name string
		want model.FileNodeType
	}{
		{dir: "", name: "inside", want: model.FileNodeTypeDirectory},
		{dir: "", name: "outside", want: model.FileNodeTypeFile},
		{dir: "", name: "to-file", want: model.FileNodeTypeFile},
		{dir: "", name: "dangling", want: model.FileNodeTypeFile},
		{dir: "real/deep", name: "up", want: model.FileNodeTypeFile},
		{dir: "real/deep", name: "own", want: model.FileNodeTypeFile},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			nodes, err := tree.List(root, tc.dir)
			require.NoError(t, err)
			assert.Equal(t, tc.want, findNode(t, nodes, tc.name).Type)
		})
	}
}
