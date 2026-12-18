package signal

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type eventsSpy struct{ calls []string }

func (spy *eventsSpy) Emit(
	context.Context,
	string,
	string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Emit")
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
