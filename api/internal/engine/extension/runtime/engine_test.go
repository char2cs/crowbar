package runtime_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type fakeTimer struct {
	clock  *fakeClock
	fire   func()
	due    time.Time
	active bool
}

func (timer *fakeTimer) Stop() (wasActive bool) {
	return timer.clock.disarm(timer)
}

func (timer *fakeTimer) Reset(delay time.Duration) (wasActive bool) {
	return timer.clock.arm(timer, timer.clock.Now().Add(delay))
}

type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	cpu     time.Duration
	timers  []*fakeTimer
	created chan struct{}
}

func newFakeClock() (clock *fakeClock) {
	return &fakeClock{now: time.Unix(0, 0), created: make(chan struct{}, 16)}
}

func (clock *fakeClock) Now() (now time.Time) {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	return clock.now
}

func (clock *fakeClock) AfterFunc(
	delay time.Duration,
	fire func(),
) (
	timer budget.Timer,
) {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	made := &fakeTimer{clock: clock, fire: fire, due: clock.now.Add(delay), active: true}
	clock.timers = append(clock.timers, made)
	clock.created <- struct{}{}
	return made
}

func (clock *fakeClock) arm(
	timer *fakeTimer,
	due time.Time,
) (
	wasActive bool,
) {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	wasActive = timer.active
	timer.due, timer.active = due, true
	return wasActive
}

func (clock *fakeClock) disarm(timer *fakeTimer) (wasActive bool) {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	wasActive = timer.active
	timer.active = false
	return wasActive
}

func (clock *fakeClock) ThreadCPU() (
	cpu cpu.Thread,
	err error,
) {
	return fakeThreadCPU{clock: clock}, nil
}

type fakeThreadCPU struct{ clock *fakeClock }

func (cpu fakeThreadCPU) Used() (
	used time.Duration,
	err error,
) {
	cpu.clock.mu.Lock()
	defer cpu.clock.mu.Unlock()
	return cpu.clock.cpu, nil
}

func (clock *fakeClock) Advance(by time.Duration) {
	clock.mu.Lock()
	clock.cpu += by
	clock.mu.Unlock()
	clock.AdvanceWall(by)
}

func (clock *fakeClock) AdvanceWall(by time.Duration) {
	clock.mu.Lock()
	clock.now = clock.now.Add(by)
	var due []*fakeTimer
	for _, timer := range clock.timers {
		if timer.active && !timer.due.After(clock.now) {
			timer.active = false
			due = append(due, timer)
		}
	}
	clock.mu.Unlock()
	for _, timer := range due {
		timer.fire()
	}
}

func TestCheck4CPUBudgetStopsRunawayGuest(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	engine := newEngine(ctx, t, cpuConfig(sharedCache(), clock))
	module := compileFixture(ctx, t, engine, benchFixture)
	spinner := spawn(ctx, t, engine, module, benchHost())
	go func() {
		<-clock.created
		clock.Advance(cpuLimit)
	}()
	_, err := act(ctx, spinner, "spin", "")
	require.ErrorIs(t, err, budget.ErrCPUBudget)
	_, err = act(ctx, spinner, "ping", "")
	require.Error(t, err)
	requirePing(ctx, t, spawn(ctx, t, engine, module, benchHost()))
}

func TestCheck4TimeBlockedInImportIsNotCharged(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	engine := newEngine(ctx, t, cpuConfig(sharedCache(), clock))
	host, child := blockedHost()
	instance := spawn(ctx, t, engine, compileFixture(ctx, t, engine, benchFixture), host)
	finished := startBlocked(ctx, instance, child)
	clock.Advance(10 * cpuLimit)
	close(child.release)
	require.NoError(t, <-finished)
}

func TestCheck4WallTimeWithoutCPUDoesNotTrap(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	engine := newEngine(ctx, t, cpuConfig(sharedCache(), clock))
	host, child := blockedHost()
	instance := spawn(ctx, t, engine, compileFixture(ctx, t, engine, benchFixture), host)
	finished := startBlocked(ctx, instance, child)
	clock.AdvanceWall(10 * cpuLimit)
	close(child.release)
	require.NoError(t, <-finished)
}

func TestCheck12GlobalMemoryBudgetAdmitsFourInstances(t *testing.T) {
	ctx := context.Background()
	engine := newEngine(ctx, t, benchConfig(sharedCache(), checkBudget))
	module := compileFixture(ctx, t, engine, benchFixture)
	var admitted []guest.Instance
	for range 4 {
		admitted = append(admitted, spawn(ctx, t, engine, module, benchHost()))
	}
	_, err := engine.Instantiate(ctx, module, benchHost())
	require.ErrorIs(t, err, memory.ErrUnavailable)
	_, err = act(ctx, admitted[0], "grow", "")
	requireCrash(t, err)
	require.NoError(t, admitted[1].Close(ctx))
	replacement, err := engine.Instantiate(ctx, module, benchHost())
	require.NoError(t, err)
	require.NoError(t, replacement.Close(ctx))
}

func TestPermissionRoundTrip(t *testing.T) {
	for _, fixture := range guestFixtures() {
		t.Run(fixture.name, func(t *testing.T) {
			ctx := context.Background()
			engine := defaultEngine(ctx, t)
			fs := &checkFs{}
			host := benchHost()
			host.Fs = fs
			instance := spawn(ctx, t, engine, compileFixture(ctx, t, engine, fixture.path), host)
			denied, err := act(ctx, instance, "denied", "")
			require.NoError(t, err)
			want := wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: denialScope}}
			require.True(t, denied.Failed)
			require.Equal(t, want, denied.Err)
			require.Equal(t, int32(1), fs.reads.Load())
			fs.approved.Store(true)
			retried, err := act(ctx, instance, "denied", "")
			require.NoError(t, err)
			require.False(t, retried.Failed)
			require.Equal(t, int32(2), fs.reads.Load())
		})
	}
}

func TestGuestCall(t *testing.T) {
	cases := []struct {
		name   string
		export string
		args   []any
		err    error
	}{
		{name: "deactivate", export: "deactivate"},
		{name: "unknown export", export: "nope", err: instance.ErrUnknownExport},
		{name: "unexpected argument", export: "deactivate", args: []any{1}, err: crash.ErrArgument},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			_, err := liveInstance(ctx, t).Call(ctx, tc.export, tc.args...)
			require.ErrorIs(t, err, tc.err)
		})
	}
}

func TestGuestUsage(t *testing.T) {
	ctx := context.Background()
	instance := liveInstance(ctx, t)

	usage := instance.Usage()

	require.False(t, usage.Held)
	require.Positive(t, usage.Memory)
}

func TestWireTypesCarryAnActionCall(t *testing.T) {
	cases := []struct {
		name   string
		origin wittypes.Origin
		id     string
		want   string
	}{
		{name: "user origin", origin: wittypes.OriginUser{}, id: "ping", want: pingResult},
		{name: "event origin", origin: wittypes.OriginEvent{Value: "fs.changed"}, id: "ping", want: pingResult},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			instance := liveInstance(ctx, t)
			value := wittypes.Context{SpaceId: testSpace, Origin: tc.origin}
			results, err := instance.Call(ctx, "action", tc.id, value, "")
			require.NoError(t, err)
			result, isAction := results[0].(witabi.Result[wittypes.ActionResult, wittypes.Error])
			require.True(t, isAction)
			require.False(t, result.Failed)
			require.Equal(t, tc.want, result.Ok.Value)
		})
	}
}

func TestWacogoInstantiateAndClose(t *testing.T) {
	ctx := context.Background()
	engine := benchRuntime(ctx, t, t.TempDir())
	module, err := engine.Compile(ctx, benchWasm(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	instance, err := engine.Instantiate(ctx, module, benchHost())
	require.NoError(t, err)
	require.NoError(t, instance.Close(ctx))
}

func cpuConfig(
	dir string,
	clock budget.Clock,
) (
	config runtime.Config,
) {
	config = benchConfig(dir, memory.GlobalLimit)
	config.Clock = clock
	config.Limits = budget.Limits{CPU: cpuLimit}
	return config
}

func liveInstance(
	ctx context.Context,
	t *testing.T,
) (
	instance guest.Instance,
) {
	t.Helper()
	engine := benchRuntime(ctx, t, t.TempDir())
	module, err := engine.Compile(ctx, benchWasm(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	instance, err = engine.Instantiate(ctx, module, benchHost())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, instance.Close(ctx)) })
	return instance
}
