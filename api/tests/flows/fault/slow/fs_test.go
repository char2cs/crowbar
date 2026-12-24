package slow_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync/atomic"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fault/slow"
	flows "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
)

func mountSlow(
	t *testing.T,
	backing string,
	paused *atomic.Int64,
) string {
	t.Helper()
	dir := t.TempDir()
	pause := func(context.Context) { paused.Add(1) }
	mounted, err := slow.NewFS(backing, pause).Mount(context.Background(), dir)
	if errors.Is(err, slow.ErrFuseUnavailable) {
		t.Skipf("FUSE mounting is not available in this environment: %v", err)
	}
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, mounted.Unmount()) })
	return dir
}

func TestSlowFSMountRejectsCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := slow.NewFS(t.TempDir(), func(context.Context) {}).Mount(ctx, t.TempDir())

	require.ErrorIs(t, err, context.Canceled)
}

const (
	stubEngine    = "#!/bin/sh\n" + flows.PathsBranch + "sleep 600 & trap 'kill $!; wait; exit 0' TERM\necho 'crowbar: ready address=unix:///nowhere'\nwait\n"
	engineStarts  = 50
	startDeadline = 30 * time.Second
)

func TestSlowFSNeverStallsAnEngineStart(t *testing.T) {
	var paused atomic.Int64
	workdir := mountSlow(t, t.TempDir(), &paused)
	binary := filepath.Join(t.TempDir(), "crowbar")
	require.NoError(t, os.WriteFile(binary, []byte(stubEngine), 0o700))
	held, err := os.Create(filepath.Join(workdir, "held"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, held.Close()) })
	previous := debug.SetGCPercent(1)
	t.Cleanup(func() { debug.SetGCPercent(previous) })
	ctx, cancel := context.WithTimeout(t.Context(), startDeadline)
	defer cancel()

	for range engineStarts {
		home, err := sandbox.NewHome(ctx, workdir, binary)
		require.NoError(t, err)
		process, err := engine.Start(ctx, engine.Spec{
			Binary:   daemon.Binary{Path: binary},
			Home:     home,
			Dir:      sandbox.LaunchDir,
			Timeouts: engine.DefaultTimeouts(),
		})
		require.NoError(t, err)
		require.NoError(t, process.Stop(ctx))
	}
}
