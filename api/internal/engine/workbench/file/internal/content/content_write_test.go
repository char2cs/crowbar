package content_test

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/content"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/pathlock"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func write(
	root string,
	path string,
	text string,
	encoding string,
) error {
	_, err := content.Write(context.Background(), pathlock.New(), root, path, model.Replacement{Content: text, Encoding: encoding})
	return err
}

func writeAbs(
	abs string,
	text string,
	encoding string,
) error {
	_, err := content.WriteAbs(context.Background(), pathlock.New(), abs, model.Replacement{Content: text, Encoding: encoding})
	return err
}

func TestWrite_CreatesFileAndParents(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, write(dir, "a/b/c.txt", "nested", ""))

	data, err := os.ReadFile(filepath.Join(dir, "a", "b", "c.txt"))
	require.NoError(t, err)
	assert.Equal(t, "nested", string(data))
}

func TestWrite_RoundTripsThroughRead(t *testing.T) {
	dir := t.TempDir()
	original := "hello\nworld\n"
	require.NoError(t, write(dir, "round.txt", original, ""))

	fc, err := content.Read(dir, "round.txt")
	require.NoError(t, err)
	assert.Equal(t, original, fc.Content)
}

func TestWrite_Base64RoundTripsThroughRead(t *testing.T) {
	dir := t.TempDir()
	binary := []byte{0x00, 0x01, 0x02, 0xFF, 0xFE}
	encoded := base64.StdEncoding.EncodeToString(binary)
	require.NoError(t, write(dir, "bin.dat", encoded, "base64"))

	fc, err := content.Read(dir, "bin.dat")
	require.NoError(t, err)
	assert.Equal(t, "base64", fc.Encoding)
	assert.Equal(t, encoded, fc.Content)
}

func TestWrite_FailsWithoutWritingWhenDirectoryIsOccupied(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "occupied"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "occupied", "keep.txt"), []byte("keep"), 0o600))

	err := write(dir, "occupied", "clobber", "")
	require.Error(t, err)

	kept, readErr := os.ReadFile(filepath.Join(dir, "occupied", "keep.txt"))
	require.NoError(t, readErr)
	assert.Equal(t, []byte("keep"), kept)
	assert.Equal(t, []string{"occupied"}, entryNames(t, dir), "no temp file may survive a failed write")
}

func TestWrite_LeavesNoTempFileOnSuccess(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, write(dir, "file.txt", "payload", ""))

	assert.Equal(t, []string{"file.txt"}, entryNames(t, dir))
}

func TestWrite_PreservesExecutableBit(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "run.sh")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho hi\n"), 0o755))

	require.NoError(t, write(dir, "run.sh", "#!/bin/sh\necho bye\n", ""))

	info, err := os.Stat(script)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o755), info.Mode().Perm())
}

func TestWrite_ThroughSymlinkKeepsLink(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "target.txt"), []byte("old"), 0o600))
	require.NoError(t, os.Symlink("target.txt", filepath.Join(dir, "link.txt")))

	require.NoError(t, write(dir, "link.txt", "new", ""))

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

	require.NoError(t, write(dir, "link.txt", "after", ""))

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

	require.ErrorIs(t, write(root, "link", "x", ""), safepath.ErrDanglingSymlink)
	require.ErrorIs(t, writeAbs(filepath.Join(root, "link"), "x", ""), safepath.ErrDanglingSymlink)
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
			err := write(root, tc.path, "pwned", "")
			require.ErrorIs(t, err, safepath.ErrPathEscapesWorkspace)
		})
	}
	assert.Empty(t, entryNames(t, outside))
}

func TestWrite_RejectsSymlinkEscape(t *testing.T) {
	outside := t.TempDir()
	root := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "link")))

	err := write(root, "link/escaped.txt", "pwned", "")
	require.ErrorIs(t, err, safepath.ErrPathEscapesWorkspace)
	assert.Empty(t, entryNames(t, outside), "write must not land outside the root via symlink")
}

func TestWrite_RefusesReadOnlyFile(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "locked.txt")
	require.NoError(t, os.WriteFile(path, []byte("original"), 0o444))

	err := write(dir, "locked.txt", "changed", "")
	require.ErrorIs(t, err, fs.ErrPermission)
	got, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, "original", string(got))

	err = writeAbs(path, "changed", "")
	require.ErrorIs(t, err, fs.ErrPermission)
}

func TestWrite_FailsWhenParentIsAFile(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "parent"), []byte("x"), 0o600))

	require.Error(t, write(dir, "parent/child.txt", "hello", ""))
}

func TestWriteAbs_RejectsRelativeAndUncleanPaths(t *testing.T) {
	for _, p := range []string{"notes.md", "/tmp/a/../notes.md", "/tmp//notes.md"} {
		t.Run(p, func(t *testing.T) {
			require.ErrorIs(t, writeAbs(p, "x", ""), safepath.ErrNotAbsolute)
		})
	}
}

func TestWriteAbs_RoundTripsBinary(t *testing.T) {
	abs := filepath.Join(t.TempDir(), "sub", "a.bin")
	encoded := base64.StdEncoding.EncodeToString([]byte{0, 0xff})
	require.NoError(t, writeAbs(abs, encoded, "base64"))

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

func replaceAt(
	dir string,
	path string,
	text string,
	base string,
) (
	string,
	error,
) {
	return content.Write(context.Background(), pathlock.New(), dir, path, model.Replacement{Content: text, BaseVersion: base})
}

func readVersion(
	t *testing.T,
	dir string,
	path string,
) string {
	t.Helper()
	fc, err := content.Read(dir, path)
	require.NoError(t, err)
	return fc.Version
}

func TestWrite_ConditionalSavesChainOnTheAnsweredVersion(t *testing.T) {
	t.Parallel()
	cases := map[string]string{"utf8 with crlf": "a\r\nb\r\n", "bom": "\ufeffa", "binary": "\x00\xff"}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "f"), []byte(raw), 0o600))

			second, err := replaceAt(dir, "f", "second\n", readVersion(t, dir, "f"))
			require.NoError(t, err)
			assert.Equal(t, readVersion(t, dir, "f"), second)
			third, err := replaceAt(dir, "f", "third", second)

			require.NoError(t, err)
			assert.Equal(t, readVersion(t, dir, "f"), third)
		})
	}
}

func TestWrite_VersionIsOfTheBytesOnDisk(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, write(dir, "lf", "a\n", ""))
	require.NoError(t, write(dir, "crlf", "a\r\n", ""))
	require.NoError(t, write(dir, "base64", base64.StdEncoding.EncodeToString([]byte("a\n")), "base64"))

	assert.NotEqual(t, readVersion(t, dir, "lf"), readVersion(t, dir, "crlf"))
	assert.Equal(t, readVersion(t, dir, "lf"), readVersion(t, dir, "base64"))
}

func TestWrite_RefusesADocumentThatIsNoLongerAsRead(t *testing.T) {
	t.Parallel()
	cases := map[string]func(path string) error{
		"changed outside": func(path string) error {
			return os.WriteFile(path, []byte("theirs"), 0o600)
		},
		"deleted": os.Remove,
		"renamed": func(path string) error {
			return os.Rename(path, path+".moved")
		},
		"parent deleted": func(path string) error {
			return os.RemoveAll(filepath.Dir(path))
		},
		"parent became a file": func(path string) error {
			return errors.Join(os.RemoveAll(filepath.Dir(path)), os.WriteFile(filepath.Dir(path), nil, 0o600))
		},
		"a directory in its place": func(path string) error {
			return errors.Join(os.Remove(path), os.Mkdir(path, 0o700))
		},
		"a dangling link in its place": func(path string) error {
			return errors.Join(os.Remove(path), os.Symlink("gone", path))
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "sub", "f")
			require.NoError(t, write(dir, "sub/f", "mine", ""))
			base := readVersion(t, dir, "sub/f")
			require.NoError(t, change(path))
			before := snapshot(t, dir)

			version, err := replaceAt(dir, "sub/f", "overwrite", base)

			require.ErrorIs(t, err, safepath.ErrDocumentChanged)
			assert.Empty(t, version)
			assert.Equal(t, before, snapshot(t, dir))
		})
	}
}

func snapshot(
	t *testing.T,
	dir string,
) (
	found map[string]string,
) {
	t.Helper()
	found = map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(
		path string,
		entry fs.DirEntry,
		err error,
	) error {
		require.NoError(t, err)
		found[path] = entry.Type().String()
		if entry.Type().IsRegular() {
			data, readErr := os.ReadFile(path)
			require.NoError(t, readErr)
			found[path] = string(data)
		}
		return nil
	}))
	return found
}

func TestWrite_AnUnreadableDocumentIsNotAConflict(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o200))

	_, err := replaceAt(dir, "f", "y", "v")

	require.ErrorIs(t, err, fs.ErrPermission)
	assert.NotErrorIs(t, err, safepath.ErrDocumentChanged)
}
