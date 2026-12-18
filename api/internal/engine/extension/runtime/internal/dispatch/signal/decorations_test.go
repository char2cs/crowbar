package signal

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type decorationsSpy struct{ calls []string }

func (spy *decorationsSpy) Get(
	context.Context,
	wit.Target,
	string,
) (
	result []wit.Decoration,
	err error,
) {
	spy.calls = append(spy.calls, "Get")
	return result, nil
}

func (spy *decorationsSpy) Set(
	context.Context,
	wit.Target,
	string,
	[]wit.Decoration,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Set")
	return result, nil
}

func (spy *decorationsSpy) Clear(
	context.Context,
	wit.Target,
	string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Clear")
	return result, nil
}

func TestCtxDecorationsForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Get", call: func(ctx context.Context) error {
			_, err := ctxDecorations{resolve: scope.From}.Get(ctx, *new(wit.Target), "")
			return err
		}},
		{name: "Set", call: func(ctx context.Context) error {
			_, err := ctxDecorations{resolve: scope.From}.Set(ctx, *new(wit.Target), "", nil)
			return err
		}},
		{name: "Clear", call: func(ctx context.Context) error {
			_, err := ctxDecorations{resolve: scope.From}.Clear(ctx, *new(wit.Target), "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &decorationsSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Decorations: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
