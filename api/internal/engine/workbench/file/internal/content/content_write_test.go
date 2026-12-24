package content_test

import (
	"encoding/base64"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/content"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestWrite_CreatesFileAndParents(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, content.Write(dir, "a/b/c.txt", "nested", ""))

	data, err := os.ReadFile(filepath.Join(dir, "a", "b", "c.txt"))
	require.NoError(t, err)
	assert.Equal(t, "nested", string(data))
}

func TestWrite_RoundTripsThroughRead(t *testing.T) {
	dir := t.TempDir()
	original := "hello\nworld\n"
	require.NoError(t, content.Write(dir, "round.txt", original, ""))

	fc, err := content.Read(dir, "round.txt")
	require.NoError(t, err)
	assert.Equal(t, original, fc.Content)
}

func TestWrite_Base64RoundTripsThroughRead(t *testing.T) {
	dir := t.TempDir()
	binary := []byte{0x00, 0x01, 0x02, 0xFF, 0xFE}
	encoded := base64.StdEncoding.EncodeToString(binary)
	require.NoError(t, content.Write(dir, "bin.dat", encoded, "base64"))

	fc, err := content.Read(dir, "bin.dat")
	require.NoError(t, err)
	assert.Equal(t, "base64", fc.Encoding)
	assert.Equal(t, encoded, fc.Content)
}

func TestWrite_FailsWithoutWritingWhenDirectoryIsOccupied(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "occupied"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "occupied", "keep.txt"), []byte("keep"), 0o600))

	err := content.Write(dir, "occupied", "clobber", "")
	require.Error(t, err)

	kept, readErr := os.ReadFile(filepath.Join(dir, "occupied", "keep.txt"))
	require.NoError(t, readErr)
	assert.Equal(t, []byte("keep"), kept)
	assert.Equal(t, []string{"occupied"}, entryNames(t, dir), "no temp file may survive a failed write")
}

func TestWrite_LeavesNoTempFileOnSuccess(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, content.Write(dir, "file.txt", "payload", ""))

	assert.Equal(t, []string{"file.txt"}, entryNames(t, dir))
}

func TestWrite_PreservesExecutableBit(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "run.sh")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho hi\n"), 0o755))

	require.NoError(t, content.Write(dir, "run.sh", "#!/bin/sh\necho bye\n", ""))

	info, err := os.Stat(script)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o755), info.Mode().Perm())
}

func TestWrite_ThroughSymlinkKeepsLink(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "target.txt"), []byte("old"), 0o600))
	require.NoError(t, os.Symlink("target.txt", filepath.Join(dir, "link.txt")))

	require.NoError(t, content.Write(dir, "link.txt", "new", ""))

	fi, err := os.Lstat(filepath.Join(dir, "link.txt"))
	require.NoError(t, err)
	assert.NotZero(t, fi.Mode()&os.ModeSymlink, "link.txt must still be a symlink")

	target, err := os.ReadFile(filepath.Join(dir, "target.txt"))
	require.NoError(t, err)
	assert.Equal(t, "new", string(target))
}

func TestWrite_ThroughSymlinkReplacesTheTargetInOneStep(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "target.txt")
	require.NoError(t, os.WriteFile(target, []byte("before"), 0o600))
	require.NoError(t, os.Symlink("target.txt", filepath.Join(dir, "link.txt")))
	held, err := os.Open(target)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, held.Close()) })

	require.NoError(t, content.Write(dir, "link.txt", "after", ""))

	old, err := io.ReadAll(held)
	require.NoError(t, err)
	assert.Equal(t, "before", string(old), "the old bytes are never truncated in place")
	now, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "after", string(now))
}

func TestWrite_RefusesDanglingSymlink(t *testing.T) {
	root := t.TempDir()
	planted := filepath.Join(t.TempDir(), "planted")
	require.NoError(t, os.Symlink(planted, filepath.Join(root, "link")))

	require.ErrorIs(t, content.Write(root, "link", "x", ""), safepath.ErrDanglingSymlink)
	require.ErrorIs(t, content.WriteAbs(filepath.Join(root, "link"), "x", ""), safepath.ErrDanglingSymlink)
	_, err := os.Lstat(planted)
	assert.ErrorIs(t, err, fs.ErrNotExist, "no write may create the link's target")
}

func TestWrite_RejectsPathEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	cases := []struct {
		name string
		path string
	}{
		{name: "parent traversal", path: "../../etc/passwd"},
		{name: "absolute path", path: "/etc/passwd"},
		{name: "mid-path escape", path: "a/../../b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := content.Write(root, tc.path, "pwned", "")
			require.ErrorIs(t, err, safepath.ErrPathEscapesWorkspace)
		})
	}
	assert.Empty(t, entryNames(t, outside))
}

func TestWrite_RejectsSymlinkEscape(t *testing.T) {
	outside := t.TempDir()
	root := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "link")))

	err := content.Write(root, "link/escaped.txt", "pwned", "")
	require.ErrorIs(t, err, safepath.ErrPathEscapesWorkspace)
	assert.Empty(t, entryNames(t, outside), "write must not land outside the root via symlink")
}

func TestWrite_RefusesReadOnlyFile(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "locked.txt")
	require.NoError(t, os.WriteFile(path, []byte("original"), 0o444))

	err := content.Write(dir, "locked.txt", "changed", "")
	require.ErrorIs(t, err, fs.ErrPermission)
	got, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, "original", string(got))

	err = content.WriteAbs(path, "changed", "")
	require.ErrorIs(t, err, fs.ErrPermission)
}

func TestWrite_FailsWhenParentIsAFile(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "parent"), []byte("x"), 0o600))

	require.Error(t, content.Write(dir, "parent/child.txt", "hello", ""))
}

func TestWriteAbs_RejectsRelativeAndUncleanPaths(t *testing.T) {
	for _, p := range []string{"notes.md", "/tmp/a/../notes.md", "/tmp//notes.md"} {
		t.Run(p, func(t *testing.T) {
			require.ErrorIs(t, content.WriteAbs(p, "x", ""), safepath.ErrNotAbsolute)
		})
	}
}

func TestWriteAbs_RoundTripsBinary(t *testing.T) {
	abs := filepath.Join(t.TempDir(), "sub", "a.bin")
	encoded := base64.StdEncoding.EncodeToString([]byte{0, 0xff})
	require.NoError(t, content.WriteAbs(abs, encoded, "base64"))

	fc, err := content.ReadAbs(abs)
	require.NoError(t, err)
	assert.Equal(t, encoded, fc.Content)
	assert.Equal(t, "base64", fc.Encoding)
}

func entryNames(
	t *testing.T,
	dir string,
) (names []string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names = make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}
