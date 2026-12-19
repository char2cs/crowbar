package guest

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tetratelabs/wazero/experimental"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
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
			built := New(tt.inner, budgetFake{err: tt.budgetErr}, budget.Limits{}, &accountFake{})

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
			built := New(&innerFake{held: tt.held}, budgetFake{}, budget.Limits{}, &accountFake{used: tt.used})

			require.Equal(t, Usage{Held: tt.held, Memory: tt.used}, built.Usage())
		})
	}
}

func TestGuestCloseReleasesTheInstanceAndItsMemory(t *testing.T) {
	inner := &innerFake{}
	account := &accountFake{}
	built := New(inner, budgetFake{}, budget.Limits{}, account)

	require.NoError(t, built.Close(context.Background()))

	require.Equal(t, 1, inner.closed)
	require.Equal(t, 1, account.closed)
}
