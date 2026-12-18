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

func TestCopy_File(t *testing.T) {
	dir := t.TempDir()
	binary := []byte{0x89, 0x50, 0x4E, 0x47, 0x00, 0xFF, 0xFE, 0x00, 0x01, 0x02}
	writeFile(t, filepath.Join(dir, "img.png"), binary)

	require.NoError(t, Copy(dir, "img.png", "img copy.png"))
	assert.Equal(t, binary, readFile(t, filepath.Join(dir, "img copy.png")))
}

func TestCopy_DirectoryIsRecursive(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "src/a.txt"), []byte("text"))
	writeFile(t, filepath.Join(dir, "src/nested/b.bin"), []byte{0x00, 0x01})

	require.NoError(t, Copy(dir, "src", "sub/src copy"))
	assert.Equal(t, []byte("text"), readFile(t, filepath.Join(dir, "sub/src copy/a.txt")))
	assert.Equal(t, []byte{0x00, 0x01}, readFile(t, filepath.Join(dir, "sub/src copy/nested/b.bin")))
}

func TestCopy_CopiesSymlinkAsLink(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "target.txt"), []byte("t"))
	require.NoError(t, os.Symlink("target.txt", filepath.Join(dir, "link")))

	require.NoError(t, Copy(dir, "link", "link copy"))
	got, err := os.Readlink(filepath.Join(dir, "link copy"))
	require.NoError(t, err)
	assert.Equal(t, "target.txt", got)
}

func TestCopy_RefusesInvalidDestinations(t *testing.T) {
	cases := []struct {
		name    string
		source  string
		dest    string
		wantErr error
	}{
		{name: "existing destination", source: "a.txt", dest: "b.txt", wantErr: fs.ErrExist},
		{name: "destination inside source", source: "src", dest: "src/inner", wantErr: fs.ErrInvalid},
		{name: "destination equal to source", source: "src", dest: "src", wantErr: fs.ErrInvalid},
		{name: "missing source", source: "nope.txt", dest: "nope copy.txt", wantErr: fs.ErrNotExist},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "a.txt"), []byte("a"))
			writeFile(t, filepath.Join(dir, "b.txt"), []byte("keep"))
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), dirPerm))
			require.ErrorIs(t, Copy(dir, tc.source, tc.dest), tc.wantErr)
			assert.Equal(t, []byte("keep"), readFile(t, filepath.Join(dir, "b.txt")), "existing destination must be untouched")
		})
	}
}

func TestCopy_FailsWhenDestinationParentIsAFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), []byte("a"))
	writeFile(t, filepath.Join(dir, "blocker"), []byte("x"))
	require.Error(t, Copy(dir, "a.txt", "blocker/sub/copy.txt"))
}

func TestCopy_RejectsPathEscape(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), []byte("a"))
	require.ErrorIs(t, Copy(dir, "a.txt", "../escape.txt"), safepath.ErrPathEscapesWorkspace)
	require.ErrorIs(t, Copy(dir, "../etc/passwd", "stolen.txt"), safepath.ErrPathEscapesWorkspace)
}

func TestCopy_RemovesPartialDestinationOnFailure(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "src/ok.txt"), []byte("ok"))
	unreadable := filepath.Join(dir, "src/secret.bin")
	writeFile(t, unreadable, []byte("no read"))
	require.NoError(t, os.Chmod(unreadable, 0o000))
	t.Cleanup(func() { _ = os.Chmod(unreadable, filePerm) })

	require.Error(t, Copy(dir, "src", "dst"))
	assertGone(t, filepath.Join(dir, "dst"))
}

func TestCopy_FailsOnUnreadableSourceDirectory(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	writeFile(t, filepath.Join(src, "f.txt"), []byte("x"))
	require.NoError(t, os.Chmod(src, 0o000))
	t.Cleanup(func() { _ = os.Chmod(src, dirPerm) })

	require.Error(t, Copy(dir, "src", "dst"))
}

func TestCopy_LeavesNoPartialFileInUnwritableDestination(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), []byte("a"))
	destDir := filepath.Join(dir, "readonly")
	require.NoError(t, os.MkdirAll(destDir, dirPerm))
	require.NoError(t, os.Chmod(destDir, 0o500))
	t.Cleanup(func() { _ = os.Chmod(destDir, dirPerm) })

	require.Error(t, Copy(dir, "a.txt", "readonly/copy.txt"))
	assertGone(t, filepath.Join(destDir, "copy.txt"))
}

func TestCopy_LeavesNoPartialDirectoryInUnwritableParent(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "src/f.txt"), []byte("x"))
	destDir := filepath.Join(dir, "readonly")
	require.NoError(t, os.MkdirAll(destDir, dirPerm))
	require.NoError(t, os.Chmod(destDir, 0o500))
	t.Cleanup(func() { _ = os.Chmod(destDir, dirPerm) })

	require.Error(t, Copy(dir, "src", "readonly/dst"))
	assertGone(t, filepath.Join(destDir, "dst"))
}

func TestCopySymlink_FailsOnNonLink(t *testing.T) {
	dir := t.TempDir()
	notALink := filepath.Join(dir, "plain.txt")
	writeFile(t, notALink, []byte("x"))
	require.Error(t, copySymlink(notALink, filepath.Join(dir, "dest")))
}

func TestCopyDir_FailsWhenDestinationExists(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	require.NoError(t, os.MkdirAll(src, dirPerm))
	dest := filepath.Join(dir, "dest")
	require.NoError(t, os.MkdirAll(dest, dirPerm))
	require.Error(t, copyDir(src, dest))
}

func TestCopyDirEntry_FailsWhenEntryVanishes(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "gone.txt")
	writeFile(t, target, []byte("x"))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.NoError(t, os.Remove(target))

	require.ErrorIs(t, copyDirEntry(dir, filepath.Join(dir, "dest"), entries[0]), fs.ErrNotExist)
}

func TestCopyFileBytes_FailsOnDirectorySource(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	require.NoError(t, os.MkdirAll(srcDir, dirPerm))
	require.Error(t, copyFileBytes(srcDir, filepath.Join(dir, "dest")))
}
