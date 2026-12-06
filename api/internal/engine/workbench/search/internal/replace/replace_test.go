package replace_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search/internal/replace"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	filePermission = 0o600
	dirPermission  = 0o755
	execPermission = 0o755
)

func writeFile(
	t *testing.T,
	dir string,
	name string,
	content string,
) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(content), filePermission))
	return path
}

func TestApplyToFile_Replaces(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		pattern     string
		replacement string
		want        string
	}{
		{name: "replaces every occurrence", content: "hello world\nhello again\n", pattern: `hello`, replacement: "goodbye", want: "goodbye world\ngoodbye again\n"},
		{name: "expands backreferences", content: "foo bar baz\n", pattern: `(foo) (bar)`, replacement: "$2 $1", want: "bar foo baz\n"},
		{name: "no match leaves content unchanged", content: "no match here\n", pattern: `xyz`, replacement: "abc", want: "no match here\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := writeFile(t, t.TempDir(), "file.go", tc.content)

			require.NoError(t, replace.ApplyToFile(path, regexp.MustCompile(tc.pattern), tc.replacement))

			data, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(data))
		})
	}
}

func TestApplyToFile_SkipsBinaryFiles(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "binary.bin")
	original := []byte{0x00, 0x01, 0x02, 0x7f}
	require.NoError(t, os.WriteFile(binPath, original, filePermission))

	require.NoError(t, replace.ApplyToFile(binPath, regexp.MustCompile(`\x00`), "X"))

	got, err := os.ReadFile(binPath)
	require.NoError(t, err)
	assert.Equal(t, original, got)
}

func TestApplyToFile_PreservesPermissionsAndContent(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "script.sh", "#!/bin/sh\nhello\n")
	require.NoError(t, os.Chmod(path, execPermission))

	require.NoError(t, replace.ApplyToFile(path, regexp.MustCompile(`hello`), "goodbye"))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(execPermission), info.Mode().Perm())
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "#!/bin/sh\ngoodbye\n", string(data))
}

func TestApplyToFile_LeavesNoTempFileBehind(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "file.go", "hello\n")

	require.NoError(t, replace.ApplyToFile(path, regexp.MustCompile(`hello`), "goodbye"))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.NotContains(t, entry.Name(), ".crowbar-replace-")
	}
}

func TestApplyToFile_MissingFileFailsToStat(t *testing.T) {
	err := replace.ApplyToFile("/nonexistent/path/file.go", regexp.MustCompile(`hello`), "goodbye")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "stat")
}

func TestApplyToFile_DirectoryFailsToSniff(t *testing.T) {
	sub := filepath.Join(t.TempDir(), "subdir")
	require.NoError(t, os.Mkdir(sub, dirPermission))

	err := replace.ApplyToFile(sub, regexp.MustCompile(`hello`), "goodbye")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "sniff")
}

func TestApplyToFile_UnreadableFileFailsToSniff(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	path := writeFile(t, t.TempDir(), "file.go", "hello\n")
	require.NoError(t, os.Chmod(path, 0o000))
	t.Cleanup(func() { _ = os.Chmod(path, filePermission) })

	err := replace.ApplyToFile(path, regexp.MustCompile(`hello`), "goodbye")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "open for sniff")
}

func TestApplyToFile_ReadOnlyDirectoryFailsToReplace(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	path := writeFile(t, dir, "file.go", "hello\n")
	require.NoError(t, os.Chmod(dir, 0o555))
	t.Cleanup(func() { _ = os.Chmod(dir, dirPermission) })

	err := replace.ApplyToFile(path, regexp.MustCompile(`hello`), "goodbye")

	require.Error(t, err)
}
