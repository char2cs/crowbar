package exporttest

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type FakeInstance struct {
	Calls   []RecordedCall
	Results []any
	Err     error
	Inspect func(Ctx context.Context)
}

func (f *FakeInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	call := RecordedCall{Export: export, Args: args}
	call.Bound, call.WasBound = bound.Bound(ctx)
	call.Deadline, call.HasLimit = ctx.Deadline()
	f.Calls = append(f.Calls, call)
	if f.Inspect != nil {
		f.Inspect(ctx)
	}
	return f.Results, f.Err
}

func (f *FakeInstance) Usage() runtime.Usage { return runtime.Usage{} }

func (f *FakeInstance) Close(context.Context) error { return nil }

func NewExports(
	instance *FakeInstance,
) *export.Exports {
	return scopetest.NewContract().Exports(instance)
}

type RecordedCall struct {
	Export   string
	Args     []any
	Bound    model.Context
	WasBound bool
	Deadline time.Time
	HasLimit bool
}

func UserContext(
	t *testing.T,
) model.Context {
	t.Helper()
	return scopetest.NewContract().Action(scopetest.SampleCall(), domain.UserOrigin())
}

func WiredArg(
	t *testing.T,
	call RecordedCall,
	index int,
) runtime.Context {
	t.Helper()
	wired, isContext := call.Args[index].(runtime.Context)
	require.True(t, isContext)
	return wired
}
