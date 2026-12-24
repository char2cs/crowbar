package slow_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fault/slow"
	flows "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func mountSlow(
	t *testing.T,
	backing string,
	paused *atomic.Int64,
) string {
	t.Helper()
	dir := t.TempDir()
	mountOn(t, backing, dir, paused)
	return dir
}

func mountAt(
	t *testing.T,
	dir string,
	paused *atomic.Int64,
) string {
	t.Helper()
	mountOn(t, t.TempDir(), dir, paused)
	return dir
}

func mountOn(
	t *testing.T,
	backing string,
	dir string,
	paused *atomic.Int64,
) {
	t.Helper()
	pause := func(context.Context) { paused.Add(1) }
	mounted, err := slow.NewFS(backing, pause).Mount(context.Background(), dir)
	if errors.Is(err, slow.ErrFuseUnavailable) {
		t.Skipf("FUSE mounting is not available in this environment: %v", err)
	}
	require.NoError(t, err)
	t.Cleanup(func() {
		err := mounted.Unmount()
		if err != nil {
			err = errors.Join(err, detach(dir))
		}
		require.NoError(t, err)
	})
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

func detach(
	dir string,
) error {
	return exec.CommandContext(context.Background(), "fusermount3", "-u", "-z", dir).Run()
}

const (
	stalledMount    = "CROWBAR_SLOW_STALLED_MOUNT"
	stallBound      = time.Minute
	stallDrain      = 5 * time.Second
	childDescriptor = 200
	movingStarts    = 200
	mountFields     = 5
)

func TestSlowFSNeverStallsAStartThatMovesADescriptor(
	t *testing.T,
) {
	if dir := os.Getenv(stalledMount); dir != "" {
		startOverTheMount(t, dir)
		return
	}
	var paused atomic.Int64
	mountSlow(t, t.TempDir(), &paused)
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), stallBound)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$")
	child.Env = append(os.Environ(), stalledMount+"="+dir)
	child.Cancel = func() error {
		return errors.Join(abortMount(dir), child.Process.Kill())
	}
	child.WaitDelay = stallDrain

	requireEnded(t, child, dir)
}

func requireEnded(
	t *testing.T,
	child *exec.Cmd,
	dir string,
) {
	t.Helper()
	var output bytes.Buffer
	child.Stdout, child.Stderr = &output, &output
	ended := make(chan error, 1)
	go func() { ended <- child.Run() }()
	select {
	case err := <-ended:
		require.NoError(t, err, "a start stalled over the mount:\n%s", &output)
	case <-time.After(stallBound + stallDrain):
		t.Fatalf("a start stalled over the mount and could not be ended: detach: %v", detach(dir))
	}
}

func startOverTheMount(
	t *testing.T,
	dir string,
) {
	t.Helper()
	held := holdAboveTheChild(t, dir)
	defer func() { require.NoError(t, syscall.Close(held)) }()
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	require.NoError(t, err)
	defer func() { require.NoError(t, null.Close()) }()
	moveTo(t, null, childDescriptor)
	defer collectUntilDone(t)()
	files := []uintptr{null.Fd(), null.Fd(), childDescriptor}

	for range movingStarts {
		pid, err := syscall.ForkExec("/bin/true", []string{"true"}, &syscall.ProcAttr{Files: files})
		require.NoError(t, err)
		_, err = syscall.Wait4(pid, nil, 0, nil)
		require.NoError(t, err)
	}
}

func holdAboveTheChild(
	t *testing.T,
	dir string,
) int {
	t.Helper()
	var paused atomic.Int64
	mounted := mountAt(t, dir, &paused)
	held, err := os.Create(filepath.Join(mounted, "held"))
	require.NoError(t, err)
	above := childDescriptor + 1
	moveTo(t, held, above)
	require.NoError(t, held.Close())
	return above
}

func moveTo(
	t *testing.T,
	file *os.File,
	descriptor int,
) {
	t.Helper()
	require.NoError(t, unix.Dup2(int(file.Fd()), descriptor))
	unix.CloseOnExec(descriptor)
}

func collectUntilDone(
	t *testing.T,
) func() {
	t.Helper()
	previous := debug.SetGCPercent(1)
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		for ctx.Err() == nil {
			runtime.GC()
		}
	}()
	return func() {
		cancel()
		<-stopped
		debug.SetGCPercent(previous)
	}
}

func abortMount(
	dir string,
) error {
	table, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return fmt.Errorf("abort mount %s: %w", dir, err)
	}
	for _, line := range strings.Split(string(table), "\n") {
		fields := strings.Fields(line)
		if len(fields) < mountFields || fields[4] != dir {
			continue
		}
		_, minor, _ := strings.Cut(fields[2], ":")
		abort := filepath.Join("/sys/fs/fuse/connections", minor, "abort")
		return errors.Join(os.WriteFile(abort, []byte("1"), 0o200), detach(dir))
	}
	return nil
}
