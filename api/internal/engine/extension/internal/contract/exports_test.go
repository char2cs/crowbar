package contract_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type recordedCall struct {
	export   string
	args     []any
	bound    model.Context
	wasBound bool
	deadline time.Time
	hasLimit bool
}

type fakeInstance struct {
	calls   []recordedCall
	results []any
	err     error
	inspect func(ctx context.Context)
}

func (f *fakeInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	call := recordedCall{export: export, args: args}
	call.bound, call.wasBound = bound.Bound(ctx)
	call.deadline, call.hasLimit = ctx.Deadline()
	f.calls = append(f.calls, call)
	if f.inspect != nil {
		f.inspect(ctx)
	}
	return f.results, f.err
}

func (f *fakeInstance) Usage() guest.Usage { return guest.Usage{} }

func (f *fakeInstance) Close(context.Context) error { return nil }

func newExports(
	instance *fakeInstance,
) *contract.Exports {
	return newContract().Exports(instance)
}

func userContext(
	t *testing.T,
) model.Context {
	t.Helper()
	return newContract().Action(sampleCall(), origin.User())
}

func wiredArg(
	t *testing.T,
	call recordedCall,
	index int,
) wittypes.Context {
	t.Helper()
	wired, isContext := call.args[index].(wittypes.Context)
	require.True(t, isContext)
	return wired
}

func TestExportsRefuseAnUnexpectedGuestResult(t *testing.T) {
	tests := []struct {
		name    string
		results []any
	}{
		{name: "no result", results: nil},
		{name: "a result of another shape", results: []any{"text"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{results: tt.results}

			_, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", userContext(t))

			require.ErrorIs(t, err, fault.ErrFailed)
		})
	}
}

func TestExportsPassTheRuntimeErrorThrough(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "a crash", err: budget.ErrCPUBudget},
		{name: "a wall clock stop", err: budget.ErrWallClock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := &fakeInstance{err: tt.err}

			_, err := newExports(instance).Serve(context.Background(), "iface", "fn", "{}", userContext(t))

			require.ErrorIs(t, err, tt.err)
		})
	}
}
