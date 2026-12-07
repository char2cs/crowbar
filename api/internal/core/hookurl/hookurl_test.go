package hookurl_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/hookurl"
)

const (
	endpointURL                = "http://127.0.0.1:4242"
	replacementURL             = "http://127.0.0.1:4343"
	runDirName                 = "run"
	endpointName               = "hooks.url"
	dirPerm        os.FileMode = 0o700
	filePerm       os.FileMode = 0o600
)

func TestPublish_ThenRead_ReturnsTheTrimmedEndpoint(t *testing.T) {
	cases := []struct {
		name      string
		published string
		want      string
	}{
		{name: "plain url", published: endpointURL, want: endpointURL},
		{name: "surrounding whitespace is trimmed", published: " " + endpointURL + " ", want: endpointURL},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			require.NoError(t, hookurl.Publish(home, tc.published))

			got, err := hookurl.Read(home)

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestPublish_Again_ReplacesThePreviousEndpoint(t *testing.T) {
	home := t.TempDir()
	require.NoError(t, hookurl.Publish(home, endpointURL))
	require.NoError(t, hookurl.Publish(home, replacementURL))

	got, err := hookurl.Read(home)

	require.NoError(t, err)
	require.Equal(t, replacementURL, got)
}

func TestRead_WithoutPublish_ReportsMissingEndpoint(t *testing.T) {
	_, err := hookurl.Read(t.TempDir())

	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestPublish_UsesPrivatePermissionsAndLeavesNoTempFile(t *testing.T) {
	home := t.TempDir()
	require.NoError(t, hookurl.Publish(home, endpointURL))

	dir := filepath.Join(home, runDirName)
	dirInfo, err := os.Stat(dir)
	require.NoError(t, err)
	require.Equal(t, dirPerm, dirInfo.Mode().Perm())

	fileInfo, err := os.Stat(filepath.Join(dir, endpointName))
	require.NoError(t, err)
	require.Equal(t, filePerm, fileInfo.Mode().Perm())

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, endpointName, entries[0].Name())
}

func TestPublish_WhenHomeIsAFile_Fails(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home")
	require.NoError(t, os.WriteFile(home, nil, filePerm))

	err := hookurl.Publish(home, endpointURL)

	require.Error(t, err)
}
