package containment_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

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
	boot  *containment.SafemodeBoot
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
		boot:  containment.NewSafemodeBoot(root, clock.Now, off),
	}
}

func (f bootFixture) crashWhileRunning(
	t *testing.T,
	trace string,
	ids ...domain.ExtensionID,
) {
	t.Helper()
	marker := containment.InflightMarker{IDs: ids}
	require.NoError(t, containment.WriteInflightMarker(f.root, marker))
	require.NoError(t, f.root.WriteFile(containment.CrashOutputFile, []byte(trace), 0o600))
}

func (f bootFixture) bootOnce(
	t *testing.T,
) []domain.ExtensionID {
	t.Helper()
	blamed, err := f.boot.Boot(context.Background())
	require.NoError(t, err)
	return blamed
}

func (f bootFixture) exits(
	t *testing.T,
) []containment.SafemodeExit {
	t.Helper()
	exits, err := containment.NewSafemodeExitLog(f.root).Recent(f.clock.Now())
	require.NoError(t, err)
	return exits
}

func TestBootFirstStartIsNormal(t *testing.T) {
	f := newBoot(t)

	require.Empty(t, f.bootOnce(t))

	require.Empty(t, f.exits(t))
	_, err := f.root.Stat(containment.CrashOutputFile)
	require.NoError(t, err)
	require.Equal(t, containment.InflightMarker{}, readMarker(t, f.root))
}

func TestBootCleanShutdownIsNotAnExit(t *testing.T) {
	f := newBoot(t)
	require.NoError(t, containment.WriteInflightMarker(f.root, containment.InflightMarker{Clean: true}))

	require.Empty(t, f.bootOnce(t))

	require.Empty(t, f.exits(t))
}

func TestBootRecordsAbnormalExits(t *testing.T) {
	tests := []struct {
		name   string
		trace  string
		expect []domain.ExtensionID
	}{
		{name: "runtime frame blames the marker", trace: wacogoTrace, expect: []domain.ExtensionID{git}},
		{name: "fatal elsewhere blames nobody", trace: "fatal error: out of memory"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newBoot(t)
			f.crashWhileRunning(t, tt.trace, git)

			require.Empty(t, f.bootOnce(t))

			want := containment.SafemodeExit{At: f.clock.Now().UTC(), Blamed: tt.expect}
			require.Equal(t, []containment.SafemodeExit{want}, f.exits(t))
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

	require.Equal(t, []domain.ExtensionID{git}, f.bootOnce(t))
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
	f.clock.advance(containment.SafemodeExitWindow)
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
	boot := containment.NewSafemodeBoot(closedRoot(t), clock.Now, &disabler{})

	_, err := boot.Boot(context.Background())

	require.Error(t, err)
}
