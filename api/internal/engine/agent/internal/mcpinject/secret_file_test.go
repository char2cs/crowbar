package mcpinject

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteSecret(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name string
		path string
	}{
		{name: "creates parents", path: filepath.Join(root, "a", "b", "secret")},
		{name: "overwrites", path: filepath.Join(root, "a", "b", "secret")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, writeSecret(tc.path, []byte("value")))
			info, err := os.Stat(tc.path)
			require.NoError(t, err)
			require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
			require.NoFileExists(t, tc.path+tempSuffix)
		})
	}
}

func TestWriteSecretParentIsFile(t *testing.T) {
	blocked := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(blocked, nil, 0o600))

	require.Error(t, writeSecret(filepath.Join(blocked, "secret"), []byte("value")))
}
