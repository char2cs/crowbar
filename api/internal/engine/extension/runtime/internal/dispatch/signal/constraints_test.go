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

type constraintsSpy struct{ calls []string }

func (spy *constraintsSpy) Set(
	context.Context,
	wittypes.Target,
	[]wittypes.Constraint,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Set")
	return result, nil
}

func (spy *constraintsSpy) Clear(
	context.Context,
	wittypes.Target,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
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
			_, err := ctxConstraints{resolve: scope.From}.Set(ctx, *new(wittypes.Target), nil)
			return err
		}},
		{name: "Clear", call: func(ctx context.Context) error {
			_, err := ctxConstraints{resolve: scope.From}.Clear(ctx, *new(wittypes.Target))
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
