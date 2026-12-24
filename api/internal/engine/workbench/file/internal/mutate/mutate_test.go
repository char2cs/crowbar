package mutate

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func escapeCases() []struct {
	name string
	path string
} {
	return []struct {
		name string
		path string
	}{
		{"parent traversal", "../../etc/passwd"},
		{"absolute path", "/etc/passwd"},
		{"mid-path escape", "a/../../b"},
	}
}

func requireEscapeRejected(
	t *testing.T,
	call func(path string) error,
) {
	t.Helper()
	for _, tc := range escapeCases() {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, call(tc.path), safepath.ErrPathEscapesWorkspace)
		})
	}
}

func writeFile(
	t *testing.T,
	path string,
	data []byte,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), dirPerm))
	require.NoError(t, os.WriteFile(path, data, filePerm))
}

func readFile(
	t *testing.T,
	path string,
) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}

func assertGone(
	t *testing.T,
	path string,
) {
	t.Helper()
	_, err := os.Lstat(path)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func TestCreateFile(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{name: "creates an empty file", path: "newfile.txt"},
		{name: "creates missing parent directories", path: "a/b/file.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			require.NoError(t, CreateFile(root, tc.path))
			info, err := os.Stat(filepath.Join(root, tc.path))
			require.NoError(t, err)
			assert.False(t, info.IsDir())
			assert.Zero(t, info.Size())
		})
	}
}

func TestCreateFile_RefusesExistingFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "exists.txt"), nil)
	require.ErrorIs(t, CreateFile(root, "exists.txt"), fs.ErrExist)
}

func TestCreateFile_FailsWhenParentIsAFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "parent"), []byte("x"))
	require.Error(t, CreateFile(root, "parent/child.txt"))
}

func TestCreateFile_RejectsPathEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	requireEscapeRejected(t, func(path string) error {
		return CreateFile(root, path)
	})
	entries, err := os.ReadDir(outside)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestCreateDir(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, CreateDir(root, "subdir/nested"))
	info, err := os.Stat(filepath.Join(root, "subdir/nested"))
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	require.NoError(t, CreateDir(root, "subdir/nested"), "an existing directory is accepted")
}

func TestCreateDir_FailsWhenPathComponentIsAFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "blocker"), []byte("x"))
	require.Error(t, CreateDir(root, "blocker/child"))
}

func TestCreateDir_RejectsPathEscape(t *testing.T) {
	root := t.TempDir()
	requireEscapeRejected(t, func(path string) error {
		return CreateDir(root, path)
	})
}

func TestRename(t *testing.T) {
	cases := []struct {
		name string
		from string
		to   string
		want string
	}{
		{name: "renames a file", from: "old.txt", to: "new.txt", want: "new.txt"},
		{name: "moves a file into a subdirectory", from: "old.txt", to: "subdir/file.txt", want: "subdir/file.txt"},
		{name: "moves a file across directories", from: "src/old.txt", to: "dst/deep/file.txt", want: "dst/deep/file.txt"},
		{name: "allows a case-only rename", from: "old.txt", to: "OLD.txt", want: "OLD.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, tc.from), []byte("data"))
			require.NoError(t, Rename(root, tc.from, tc.to))
			assert.Equal(t, []byte("data"), readFile(t, filepath.Join(root, tc.want)))
		})
	}
}

func TestRename_RefusesOccupiedFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "src.txt"), []byte("SOURCE"))
	writeFile(t, filepath.Join(root, "dst.txt"), []byte("PRECIOUS"))
	require.ErrorIs(t, Rename(root, "src.txt", "dst.txt"), fs.ErrExist)
	assert.Equal(t, []byte("PRECIOUS"), readFile(t, filepath.Join(root, "dst.txt")), "existing destination must be untouched")
	assert.Equal(t, []byte("SOURCE"), readFile(t, filepath.Join(root, "src.txt")), "source must survive a refused clobber")
}

func TestRename_RefusesOccupiedDirectory(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "from"), dirPerm))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "to"), dirPerm))
	require.ErrorIs(t, Rename(root, "from", "to"), fs.ErrExist)
	_, err := os.Stat(filepath.Join(root, "from"))
	require.NoError(t, err, "source directory must survive a refused clobber")
}

func TestRename_FailsWithoutSource(t *testing.T) {
	require.Error(t, Rename(t.TempDir(), "nonexistent.txt", "dest.txt"))
}

func TestRename_FailsWhenDestinationParentIsAFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "src.txt"), []byte("data"))
	writeFile(t, filepath.Join(root, "blocker"), []byte("x"))
	require.Error(t, Rename(root, "src.txt", "blocker/subdir/dst.txt"))
}

func TestRename_RejectsPathEscape(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "src.txt"), []byte("x"))
	requireEscapeRejected(t, func(path string) error {
		return Rename(root, path, "dest.txt")
	})
	requireEscapeRejected(t, func(path string) error {
		return Rename(root, "src.txt", path)
	})
	_, err := os.Stat(filepath.Join(root, "src.txt"))
	require.NoError(t, err)
}

func TestDelete(t *testing.T) {
	cases := []struct {
		name string
		seed string
		path string
	}{
		{name: "removes a file", seed: "del.txt", path: "del.txt"},
		{name: "removes a directory tree", seed: "sub/nested/f.txt", path: "sub"},
		{name: "ignores a missing path", seed: "other.txt", path: "nonexistent.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, tc.seed), nil)
			require.NoError(t, Delete(root, tc.path))
			assertGone(t, filepath.Join(root, tc.path))
		})
	}
}

func TestDelete_RejectsPathEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	victim := filepath.Join(outside, "important.txt")
	writeFile(t, victim, []byte("keep me"))
	requireEscapeRejected(t, func(path string) error {
		return Delete(root, path)
	})
	_, err := os.Stat(victim)
	require.NoError(t, err)
}

func TestDelete_RejectsSymlinkEscape(t *testing.T) {
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "victim.txt"), []byte("keep"))
	root := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "link")))

	require.ErrorIs(t, Delete(root, "link/victim.txt"), safepath.ErrPathEscapesWorkspace)
	_, err := os.Stat(filepath.Join(outside, "victim.txt"))
	require.NoError(t, err, "victim outside the root must survive")
}

func TestDelete_SurfacesPermissionError(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "locked")
	writeFile(t, filepath.Join(target, "child.txt"), []byte("x"))
	require.NoError(t, os.Chmod(target, 0o500))
	t.Cleanup(func() { _ = os.Chmod(target, dirPerm) })

	require.Error(t, Delete(dir, "locked"))
}

func TestALinkPointingOutsideIsRenamedAndDeletedAsALink(t *testing.T) {
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "victim.txt"), []byte("keep"))
	root := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "link")))

	require.NoError(t, Rename(root, "link", "moved"))
	require.NoError(t, Delete(root, "moved"))

	assertGone(t, filepath.Join(root, "moved"))
	assert.Equal(t, []byte("keep"), readFile(t, filepath.Join(outside, "victim.txt")))
}
