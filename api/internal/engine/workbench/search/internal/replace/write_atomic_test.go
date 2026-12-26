package replace_test

import (
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search/internal/replace"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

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

func TestApplyToFile_ReadOnlyDirectoryFailsToReplace(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	path := writeFile(t, dir, "file.go", "hello\n")
	require.NoError(t, os.Chmod(dir, 0o555))
	t.Cleanup(func() { _ = os.Chmod(dir, dirPermission) })

	err := replace.ApplyToFile(path, regexp.MustCompile(`hello`), "goodbye")

	require.Error(t, err)
}
