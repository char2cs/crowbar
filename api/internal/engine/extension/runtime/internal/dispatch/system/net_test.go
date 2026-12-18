package system

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type netSpy struct{ calls []string }

func (spy *netSpy) Fetch(
	context.Context,
	wit.NetRequest,
) (
	result wit.Result[wit.NetResponse, wit.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Fetch")
	return result, nil
}

func TestCtxNetForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Fetch", call: func(ctx context.Context) error {
			_, err := ctxNet{resolve: scope.From}.Fetch(ctx, *new(wit.NetRequest))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &netSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Net: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
