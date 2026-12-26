package safemode_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/safemode"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	git   extension.ID = "git"
	other extension.ID = "other"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(
	d time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func openRoot(
	t *testing.T,
) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = root.Close() })
	return root
}

func closedRoot(
	t *testing.T,
) *os.Root {
	t.Helper()
	root := openRoot(t)
	require.NoError(t, root.Close())
	return root
}

func readMarker(
	t *testing.T,
	root *os.Root,
) inflight.Marker {
	t.Helper()
	marker, err := inflight.ReadMarker(root)
	require.NoError(t, err)
	return marker
}

const wacogoTrace = "goroutine 7:\ngithub.com/partite-ai/wacogo/component.call"

type disabler struct {
	calls int
	err   error
}

func (d *disabler) DisableAll(
	context.Context,
) error {
	d.calls++
	return d.err
}

type bootFixture struct {
	root  *os.Root
	clock *fakeClock
	off   *disabler
	boot  interface {
		Boot(
			ctx context.Context,
		) (
			blamed []extension.ID,
			err error,
		)
	}
}

func newBoot(
	t *testing.T,
) bootFixture {
	t.Helper()
	resetCrashOutput(t)
	root := openRoot(t)
	clock := &fakeClock{now: time.Unix(1_000, 0)}
	off := &disabler{}
	return bootFixture{
		root:  root,
		clock: clock,
		off:   off,
		boot:  safemode.NewBooter(root, clock.Now, off.DisableAll, slog.New(slog.DiscardHandler)),
	}
}

func (f bootFixture) crashWhileRunning(
	t *testing.T,
	trace string,
	ids ...extension.ID,
) {
	t.Helper()
	marker := inflight.Marker{IDs: ids}
	require.NoError(t, inflight.WriteMarker(f.root, marker))
	require.NoError(t, f.root.WriteFile(safemode.CrashOutputFile, []byte(trace), 0o600))
}

func (f bootFixture) bootOnce(
	t *testing.T,
) []extension.ID {
	t.Helper()
	blamed, err := f.boot.Boot(context.Background())
	require.NoError(t, err)
	return blamed
}

func (f bootFixture) exits(
	t *testing.T,
) []safemode.Exit {
	t.Helper()
	exits, err := safemode.NewExitLog(f.root).Recent(f.clock.Now())
	require.NoError(t, err)
	return exits
}

func TestBootFirstStartIsNormal(t *testing.T) {
	f := newBoot(t)

	require.Empty(t, f.bootOnce(t))

	require.Empty(t, f.exits(t))
	_, err := f.root.Stat(safemode.CrashOutputFile)
	require.NoError(t, err)
	require.Equal(t, inflight.Marker{}, readMarker(t, f.root))
}

func TestBootCleanShutdownIsNotAnExit(t *testing.T) {
	f := newBoot(t)
	require.NoError(t, inflight.WriteMarker(f.root, inflight.Marker{Clean: true}))

	require.Empty(t, f.bootOnce(t))

	require.Empty(t, f.exits(t))
}

func TestBootRecordsAbnormalExits(t *testing.T) {
	tests := []struct {
		name   string
		trace  string
		expect []extension.ID
	}{
		{name: "runtime frame blames the marker", trace: wacogoTrace, expect: []extension.ID{git}},
		{name: "fatal elsewhere blames nobody", trace: "fatal error: out of memory"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newBoot(t)
			f.crashWhileRunning(t, tt.trace, git)

			require.Empty(t, f.bootOnce(t))

			want := safemode.Exit{At: f.clock.Now().UTC(), Blamed: tt.expect}
			require.Equal(t, []safemode.Exit{want}, f.exits(t))
		})
	}
}

func TestBootEntersSafeModeOnThirdBlamedExit(t *testing.T) {
	f := newBoot(t)
	for range 2 {
		f.crashWhileRunning(t, wacogoTrace, git)
		require.Empty(t, f.bootOnce(t))
		f.clock.advance(time.Minute)
	}
	require.Zero(t, f.off.calls)

	f.crashWhileRunning(t, wacogoTrace, git, other)

	require.Equal(t, []extension.ID{git}, f.bootOnce(t))
	require.Equal(t, 1, f.off.calls)
	require.Empty(t, f.exits(t))
}

func TestBootAfterSafeModeStartsNormally(t *testing.T) {
	f := newBoot(t)
	for range 3 {
		f.crashWhileRunning(t, wacogoTrace, git)
		f.bootOnce(t)
	}

	require.Empty(t, f.bootOnce(t))
	require.Equal(t, 1, f.off.calls)
}

func TestBootIgnoresExitsOlderThanThirtyMinutes(t *testing.T) {
	f := newBoot(t)
	for range 2 {
		f.crashWhileRunning(t, wacogoTrace, git)
		f.bootOnce(t)
	}
	f.clock.advance(safemode.ExitWindow)
	f.crashWhileRunning(t, wacogoTrace, git)

	require.Empty(t, f.bootOnce(t))
	require.Zero(t, f.off.calls)
}

func TestBootReportsDisableFailure(t *testing.T) {
	f := newBoot(t)
	f.off.err = errors.New("store closed")
	for range 2 {
		f.crashWhileRunning(t, wacogoTrace, git)
		f.bootOnce(t)
	}
	f.crashWhileRunning(t, wacogoTrace, git)

	_, err := f.boot.Boot(context.Background())

	require.ErrorContains(t, err, "store closed")
	require.Len(t, f.exits(t), 3)
}

func TestBootFailsOnClosedRoot(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1_000, 0)}
	boot := safemode.NewBooter(closedRoot(t), clock.Now, (&disabler{}).DisableAll, slog.New(slog.DiscardHandler))

	_, err := boot.Boot(context.Background())

	require.Error(t, err)
}

type refusedBoot struct {
	name     string
	running  bool
	recorded int
	blamed   []extension.ID
	files    []string
}

func TestBootGoesOnWhenTheDiskRefusesItsFiles(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	tests := []refusedBoot{
		{name: "a clean run", files: []string{safemode.CrashOutputFile, inflight.File}},
		{name: "an exit it cannot record", running: true, files: []string{safemode.ExitsFile, safemode.CrashOutputFile, inflight.File}},
		{name: "exits read earlier still count", recorded: 3, blamed: []extension.ID{git}, files: []string{safemode.ExitsFile, safemode.CrashOutputFile, inflight.File}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt refusedBoot) run(
	t *testing.T,
) {
	resetCrashOutput(t)
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, root.Close()) })
	clock := &fakeClock{now: time.Unix(1_000, 0)}
	off := &disabler{}
	for range tt.recorded {
		require.NoError(t, safemode.NewExitLog(root).Append(safemode.Exit{At: clock.Now(), Blamed: []extension.ID{git}}))
	}
	require.NoError(t, inflight.WriteMarker(root, inflight.Marker{Clean: !tt.running}))
	require.NoError(t, root.WriteFile(safemode.CrashOutputFile, nil, 0o600))
	require.NoError(t, os.Chmod(dir, 0o500))
	t.Cleanup(func() { require.NoError(t, os.Chmod(dir, 0o700)) })
	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, nil))

	blamed, err := safemode.NewBooter(root, clock.Now, off.DisableAll, logger).Boot(t.Context())

	require.NoError(t, err)
	require.Equal(t, tt.blamed, blamed)
	require.Equal(t, len(tt.blamed), off.calls)
	require.Equal(t, len(tt.files), strings.Count(logged.String(), "level=WARN"))
	for _, file := range tt.files {
		require.Contains(t, logged.String(), "file="+file+" ")
	}
}
