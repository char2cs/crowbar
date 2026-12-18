package signal

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type callsSpy struct{ calls []string }

func (spy *callsSpy) Pending(
	context.Context,
	uint64,
	wittypes.ToolResult,
	string,
) (
	result string,
	err error,
) {
	spy.calls = append(spy.calls, "Pending")
	return result, nil
}

func (spy *callsSpy) Complete(
	context.Context,
	string,
	wittypes.ToolResult,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Complete")
	return result, nil
}

func (spy *callsSpy) List(
	context.Context,
	string,
) (
	result []string,
	err error,
) {
	spy.calls = append(spy.calls, "List")
	return result, nil
}

func (spy *callsSpy) Fail(
	context.Context,
	string,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Fail")
	return result, nil
}

func TestCtxCallsForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Pending", call: func(ctx context.Context) error {
			_, err := ctxCalls{resolve: scope.From}.Pending(ctx, 0, *new(wittypes.ToolResult), "")
			return err
		}},
		{name: "Complete", call: func(ctx context.Context) error {
			_, err := ctxCalls{resolve: scope.From}.Complete(ctx, "", *new(wittypes.ToolResult))
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxCalls{resolve: scope.From}.List(ctx, "")
			return err
		}},
		{name: "Fail", call: func(ctx context.Context) error {
			_, err := ctxCalls{resolve: scope.From}.Fail(ctx, "", "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &callsSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Calls: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
