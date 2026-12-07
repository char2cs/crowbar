package fault_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

func mountSlow(
	t *testing.T,
	backing string,
	paused *atomic.Int64,
) string {
	t.Helper()
	dir := t.TempDir()
	pause := func(context.Context) { paused.Add(1) }
	mounted, err := fault.NewSlowFS(backing, pause).Mount(context.Background(), dir)
	if errors.Is(err, fault.ErrFuseUnavailable) {
		t.Skip("FUSE mounting is not available in this environment")
	}
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, mounted.Unmount()) })
	return dir
}

func TestSlowFSMountRejectsCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fault.NewSlowFS(t.TempDir(), func(context.Context) {}).Mount(ctx, t.TempDir())

	require.ErrorIs(t, err, context.Canceled)
}
