package guest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tetratelabs/wazero/experimental"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
)

var errBudget = errors.New("budget exhausted")

type innerFake struct {
	results []any
	err     error
	held    bool
	exports []string
	closed  int
}

func (fake *innerFake) Call(
	_ context.Context,
	export string,
	_ ...any,
) (
	results []any,
	err error,
) {
	fake.exports = append(fake.exports, export)
	return fake.results, fake.err
}

func (fake *innerFake) Held() (held bool) {
	return fake.held
}

func (fake *innerFake) Close(context.Context) (err error) {
	fake.closed++
	return nil
}

type budgetFake struct {
	budget.Runner
	err error
}

func (fake budgetFake) Run(
	ctx context.Context,
	_ budget.Limits,
	call func(ctx context.Context) error,
) (
	err error,
) {
	if fake.err != nil {
		return fake.err
	}
	return call(ctx)
}

type accountFake struct {
	used   uint64
	closed int
}

func (fake *accountFake) Allocate(
	uint64,
	uint64,
) (
	memory experimental.LinearMemory,
) {
	return nil
}

func (fake *accountFake) Used() (used uint64) {
	return fake.used
}

func (fake *accountFake) Close() {
	fake.closed++
}

func TestGuestCall(t *testing.T) {
	tests := []struct {
		name        string
		inner       *innerFake
		budgetErr   error
		wantResults []any
		wantErr     error
		wantCalls   []string
	}{
		{name: "results pass through", inner: &innerFake{results: []any{"ok"}}, wantResults: []any{"ok"}, wantCalls: []string{"action"}},
		{name: "guest error", inner: &innerFake{err: errBudget}, wantErr: errBudget, wantCalls: []string{"action"}},
		{name: "budget refuses the call", inner: &innerFake{results: []any{"ok"}}, budgetErr: errBudget, wantErr: errBudget},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built := New(tt.inner, budgetFake{err: tt.budgetErr}, budget.Limits{}, nil, &accountFake{})

			results, err := built.Call(context.Background(), "action")

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantResults, results)
			require.Equal(t, tt.wantCalls, tt.inner.exports)
		})
	}
}

func TestGuestUsage(t *testing.T) {
	tests := []struct {
		name string
		held bool
		used uint64
	}{
		{name: "idle", used: 4096},
		{name: "holding handles", held: true, used: 8192},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built := New(&innerFake{held: tt.held}, budgetFake{}, budget.Limits{}, nil, &accountFake{used: tt.used})

			require.Equal(t, Usage{Held: tt.held, Memory: tt.used}, built.Usage())
		})
	}
}

func TestGuestCloseReleasesTheInstanceAndItsMemory(t *testing.T) {
	inner := &innerFake{}
	account := &accountFake{}
	built := New(inner, budgetFake{}, budget.Limits{}, nil, account)

	require.NoError(t, built.Close(context.Background()))

	require.Equal(t, 1, inner.closed)
	require.Equal(t, 1, account.closed)
}

type spinClock struct {
	used   time.Duration
	timers []*spinTimer
}

type spinTimer struct {
	delay time.Duration
	fire  func()
	armed bool
}

func (timer *spinTimer) Stop() (wasActive bool) {
	wasActive = timer.armed
	timer.armed = false
	return wasActive
}

func (timer *spinTimer) Reset(delay time.Duration) (wasActive bool) {
	wasActive = timer.armed
	timer.delay, timer.armed = delay, true
	return wasActive
}

func (clock *spinClock) Now() (now time.Time) {
	return time.Unix(0, 0)
}

func (clock *spinClock) Used() (
	used time.Duration,
	err error,
) {
	return clock.used, nil
}

func (clock *spinClock) ThreadCPU() (
	thread cpu.Thread,
	err error,
) {
	return clock, nil
}

func (clock *spinClock) AfterFunc(
	delay time.Duration,
	fire func(),
) (
	timer budget.Timer,
) {
	made := &spinTimer{delay: delay, fire: fire, armed: true}
	clock.timers = append(clock.timers, made)
	return made
}

func (clock *spinClock) spin(elapsed time.Duration) {
	clock.used += elapsed
	for _, timer := range clock.timers {
		if timer.armed && timer.delay <= elapsed {
			timer.armed = false
			timer.fire()
		}
	}
}

type spinFake struct {
	innerFake
	clock   *spinClock
	elapsed time.Duration
}

func (fake *spinFake) Call(
	ctx context.Context,
	_ string,
	_ ...any,
) (
	results []any,
	err error,
) {
	fake.clock.spin(fake.elapsed)
	return nil, context.Cause(ctx)
}

func TestGuestCallCPUPerExport(t *testing.T) {
	limits := budget.Limits{
		CPU:       time.Second,
		Wall:      time.Hour,
		PerExport: map[string]time.Duration{"migrate": 0, "serve": time.Minute},
	}
	tests := []struct {
		name     string
		export   string
		elapsed  time.Duration
		declared map[string]time.Duration
		wantErr  error
	}{
		{name: "export without an entry keeps the default", export: "action", elapsed: 2 * time.Second, wantErr: budget.ErrCPUBudget},
		{name: "migrate has no cpu limit", export: "migrate", elapsed: 10 * time.Minute},
		{name: "migrate keeps the wall clock", export: "migrate", elapsed: 2 * time.Hour, wantErr: budget.ErrWallClock},
		{name: "an entry below its limit", export: "serve", elapsed: 2 * time.Second},
		{name: "an entry past its limit", export: "serve", elapsed: 2 * time.Minute, wantErr: budget.ErrCPUBudget},
		{name: "declared value raises the default", export: "action", elapsed: 2 * time.Second, declared: map[string]time.Duration{"action": 5 * time.Second}},
		{name: "declared value wins over the entry", export: "serve", elapsed: 2 * time.Second, declared: map[string]time.Duration{"serve": time.Second}, wantErr: budget.ErrCPUBudget},
		{name: "declaration for another export is ignored", export: "action", elapsed: 2 * time.Second, declared: map[string]time.Duration{"slot": time.Hour}, wantErr: budget.ErrCPUBudget},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := &spinClock{}
			inner := &spinFake{clock: clock, elapsed: tt.elapsed}
			built := New(inner, budget.New(clock), limits, tt.declared, &accountFake{})

			_, err := built.Call(context.Background(), tt.export)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
