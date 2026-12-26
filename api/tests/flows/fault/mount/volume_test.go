package mount_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fault/mount"
)

const (
	limitedBytes = 1 << 20
	overfill     = 4 * limitedBytes
)

func TestALimitedVolumeFillsUp(t *testing.T) {
	dir := t.TempDir()
	limited := mount.NewLimited(dir, limitedBytes)
	err := limited.Mount(context.Background())
	if errors.Is(err, mount.ErrMountDenied) {
		t.Skip("mounting needs privileges this environment does not grant")
	}
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, limited.Unmount(context.Background())) })

	err = os.WriteFile(filepath.Join(dir, "fill"), make([]byte, overfill), testkit.ScratchMode)

	require.ErrorIs(t, err, syscall.ENOSPC)
}
