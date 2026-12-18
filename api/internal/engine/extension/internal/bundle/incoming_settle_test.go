package bundle_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestIncomingDiscard(t *testing.T) {
	home := t.TempDir()
	queued(t, home, "a.crowbar-ext")
	incoming := bundle.NewIncoming(home, quiet())
	path := filepath.Join(home, "incoming", "a.crowbar-ext")

	require.NoError(t, incoming.Discard(path))
	require.NoFileExists(t, path)
	require.NoError(t, incoming.Discard(path))
}

func TestIncomingQuarantineMovesTheFileToFailed(t *testing.T) {
	home := t.TempDir()
	queued(t, home, "a.crowbar-ext")
	path := filepath.Join(home, "incoming", "a.crowbar-ext")

	require.NoError(t, bundle.NewIncoming(home, quiet()).Quarantine(path))

	require.NoFileExists(t, path)
	require.FileExists(t, filepath.Join(home, "incoming", "failed", "a.crowbar-ext"))
}

func TestIncomingRefusesPathsOutsideTheQueue(t *testing.T) {
	home := t.TempDir()
	queued(t, home)
	outside := filepath.Join(t.TempDir(), "keep.txt")
	require.NoError(t, os.WriteFile(outside, []byte("x"), 0o600))
	incoming := bundle.NewIncoming(home, quiet())

	require.ErrorIs(t, incoming.Discard(outside), fault.ErrInvalid)
	require.ErrorIs(t, incoming.Quarantine(outside), fault.ErrInvalid)
	require.FileExists(t, outside)
}
