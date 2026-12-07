package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type callsSpy struct{ calls []string }

func (spy *callsSpy) Pending(
	context.Context,
	uint64,
	ToolResult,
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
	ToolResult,
) (
	result Result[Unit, Error],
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
	result Result[Unit, Error],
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
			_, err := ctxCalls{resolve: importsFrom}.Pending(ctx, 0, *new(ToolResult), "")
			return err
		}},
		{name: "Complete", call: func(ctx context.Context) error {
			_, err := ctxCalls{resolve: importsFrom}.Complete(ctx, "", *new(ToolResult))
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxCalls{resolve: importsFrom}.List(ctx, "")
			return err
		}},
		{name: "Fail", call: func(ctx context.Context) error {
			_, err := ctxCalls{resolve: importsFrom}.Fail(ctx, "", "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &callsSpy{}
			ctx := WithImports(context.Background(), Imports{Calls: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
