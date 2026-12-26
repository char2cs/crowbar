package double_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
)

func TestFlowsPathsPointAtTheFixtureTree(t *testing.T) {
	tests := []struct {
		name string
		path string
		leaf string
	}{
		{"flows", double.FlowsDir(), "flows"},
		{"api", double.APIDir(), "api"},
		{"fixture space", double.FixtureSpace(), "main"},
		{"provider scripts", double.ProviderScripts(), "providers"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.DirExists(t, tc.path)
			require.Equal(t, tc.leaf, filepath.Base(tc.path))
		})
	}
}

func TestTablesExposeTheBindingDirectory(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join(double.FlowsDir(), "binding"))
	require.NoError(t, err)
	opened, err := double.Tables().Open(entries[0].Name())
	require.NoError(t, err)
	require.NoError(t, opened.Close())
}
