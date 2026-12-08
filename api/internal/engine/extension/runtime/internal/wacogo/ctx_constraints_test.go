package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type constraintsSpy struct{ calls []string }

func (spy *constraintsSpy) Set(
	context.Context,
	Target,
	[]Constraint,
) (
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Set")
	return result, nil
}

func (spy *constraintsSpy) Clear(
	context.Context,
	Target,
) (
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Clear")
	return result, nil
}

func TestCtxConstraintsForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Set", call: func(ctx context.Context) error {
			_, err := ctxConstraints{resolve: importsFrom}.Set(ctx, *new(Target), nil)
			return err
		}},
		{name: "Clear", call: func(ctx context.Context) error {
			_, err := ctxConstraints{resolve: importsFrom}.Clear(ctx, *new(Target))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &constraintsSpy{}
			ctx := WithImports(context.Background(), Imports{Constraints: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
