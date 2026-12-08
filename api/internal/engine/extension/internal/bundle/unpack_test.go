package bundle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInstall_UnpacksEveryFileIntoItsVersionDirectory(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	install(t, unpacker, "1.0.0")

	tests := []struct {
		name string
		want string
	}{
		{name: wasmFile, want: "wasm-1.0.0"},
		{name: indexFile, want: "<html>1.0.0</html>"},
		{name: assetFile, want: "console.log(1)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := os.ReadFile(filepath.Join(home, "demo", "1.0.0", tt.name))

			require.NoError(t, err)
			require.Equal(t, tt.want, string(got))
		})
	}
	require.FileExists(t, filepath.Join(home, "demo", "1.0.0", manifestFile))
}

func TestInstall_LeavesNoPartialDirectoryBehind(t *testing.T) {
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	install(t, unpacker, "1.0.0")

	entries, err := os.ReadDir(filepath.Join(home, "demo"))

	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	require.ElementsMatch(t, []string{".current", "1.0.0"}, names)
}
