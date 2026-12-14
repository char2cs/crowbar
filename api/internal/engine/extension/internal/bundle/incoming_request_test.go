package bundle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

type requestCase struct {
	name    string
	request bundle.UninstallRequest
	prior   bool
}

func TestIncomingRequest(t *testing.T) {
	tests := []requestCase{
		{name: "writes the request under its id", request: bundle.UninstallRequest{ID: "quill", Version: "1.0.0", Digest: "abc"}},
		{name: "replaces an earlier request for the id", request: bundle.UninstallRequest{ID: "quill", Version: "2.0.0", Digest: "def"}, prior: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c requestCase) check(t *testing.T) {
	home := t.TempDir()
	incoming := bundle.NewIncoming(home, quiet())
	if c.prior {
		require.NoError(t, incoming.Request(bundle.UninstallRequest{ID: "quill", Version: "1.0.0", Digest: "abc"}))
	}

	require.NoError(t, incoming.Request(c.request))

	got, err := bundle.ReadUninstallRequest(filepath.Join(home, "incoming", "uninstall-quill.json"))
	require.NoError(t, err)
	require.Equal(t, c.request, got)
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestIncomingRequestFailsWhenTheDirectoryCannotBeMade(t *testing.T) {
	home := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(home, []byte("x"), 0o600))

	err := bundle.NewIncoming(home, quiet()).Request(bundle.UninstallRequest{ID: "quill"})

	require.Error(t, err)
}
