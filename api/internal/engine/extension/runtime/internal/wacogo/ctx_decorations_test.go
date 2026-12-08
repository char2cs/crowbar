package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type decorationsSpy struct{ calls []string }

func (spy *decorationsSpy) Get(
	context.Context,
	Target,
	string,
) (
	result []Decoration,
	err error,
) {
	spy.calls = append(spy.calls, "Get")
	return result, nil
}

func (spy *decorationsSpy) Set(
	context.Context,
	Target,
	string,
	[]Decoration,
) (
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Set")
	return result, nil
}

func (spy *decorationsSpy) Clear(
	context.Context,
	Target,
	string,
) (
	result Result[Unit, Error],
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
			_, err := ctxDecorations{resolve: importsFrom}.Get(ctx, *new(Target), "")
			return err
		}},
		{name: "Set", call: func(ctx context.Context) error {
			_, err := ctxDecorations{resolve: importsFrom}.Set(ctx, *new(Target), "", nil)
			return err
		}},
		{name: "Clear", call: func(ctx context.Context) error {
			_, err := ctxDecorations{resolve: importsFrom}.Clear(ctx, *new(Target), "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &decorationsSpy{}
			ctx := WithImports(context.Background(), Imports{Decorations: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
