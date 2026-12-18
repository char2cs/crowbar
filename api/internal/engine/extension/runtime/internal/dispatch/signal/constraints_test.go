package signal

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type constraintsSpy struct{ calls []string }

func (spy *constraintsSpy) Set(
	context.Context,
	wit.Target,
	[]wit.Constraint,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Set")
	return result, nil
}

func (spy *constraintsSpy) Clear(
	context.Context,
	wit.Target,
) (
	result wit.Result[wit.Unit, wit.Error],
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
			_, err := ctxConstraints{resolve: scope.From}.Set(ctx, *new(wit.Target), nil)
			return err
		}},
		{name: "Clear", call: func(ctx context.Context) error {
			_, err := ctxConstraints{resolve: scope.From}.Clear(ctx, *new(wit.Target))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &constraintsSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Constraints: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
