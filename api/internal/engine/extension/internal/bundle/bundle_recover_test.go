package bundle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func TestRecover(t *testing.T) {
	tests := []struct {
		name string
		gone []string
		kept []string
	}{
		{name: "empty home"},
		{
			name: "removes partial unpacks and temp files",
			gone: []string{"demo/.unpack-1/x", "demo/.tmp-2", "incoming/.tmp-3"},
			kept: []string{"demo/1.0.0/keep"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			seedAll(t, home, tt.gone)
			seedAll(t, home, tt.kept)

			require.NoError(t, bundle.NewUnpacker(home, fakeSpecs{}, &fakeCompiler{}).Recover())

			requireGone(t, home, tt.gone)
			requireKept(t, home, tt.kept)
		})
	}
}

func seedAll(
	t *testing.T,
	home string,
	rels []string,
) {
	t.Helper()
	for _, rel := range rels {
		leave(t, home, rel)
	}
}

func requireGone(
	t *testing.T,
	home string,
	rels []string,
) {
	t.Helper()
	for _, rel := range rels {
		require.NoFileExists(t, filepath.Join(home, rel))
	}
}

func requireKept(
	t *testing.T,
	home string,
	rels []string,
) {
	t.Helper()
	for _, rel := range rels {
		require.FileExists(t, filepath.Join(home, rel))
	}
}

func TestRecover_MissingHome(t *testing.T) {
	unpacker := bundle.NewUnpacker(filepath.Join(t.TempDir(), "absent"), fakeSpecs{}, &fakeCompiler{})

	require.NoError(t, unpacker.Recover())
}

func TestRecover_HomeIsAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))

	require.Error(t, bundle.NewUnpacker(path, fakeSpecs{}, &fakeCompiler{}).Recover())
}
