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

type eventsSpy struct{ calls []string }

func (spy *eventsSpy) Emit(
	context.Context,
	string,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Emit")
	return result, nil
}

func (spy *eventsSpy) Spread(
	context.Context,
	string,
	string,
	[]string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Spread")
	return result, nil
}

func TestCtxEventsForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Emit", call: func(ctx context.Context) error {
			_, err := ctxEvents{resolve: scope.From}.Emit(ctx, "", "")
			return err
		}},
		{name: "Spread", call: func(ctx context.Context) error {
			_, err := ctxEvents{resolve: scope.From}.Spread(ctx, "", "", nil)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &eventsSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Events: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
