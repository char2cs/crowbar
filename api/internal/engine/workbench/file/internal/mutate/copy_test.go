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

func TestCopy_KeepsThePermissionsOfEveryFile(t *testing.T) {
	cases := []struct {
		name string
		mode os.FileMode
	}{
		{name: "script", mode: 0o755},
		{name: "plain", mode: 0o644},
		{name: "private", mode: 0o600},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "src", tc.name)
			writeFile(t, source, []byte("x"))
			require.NoError(t, os.Chmod(source, tc.mode))

			require.NoError(t, Copy(dir, "src", "dst"))

			info, err := os.Stat(filepath.Join(dir, "dst", tc.name))
			require.NoError(t, err)
			assert.Equal(t, tc.mode, info.Mode().Perm())
		})
	}
}
