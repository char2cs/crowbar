package system

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type netSpy struct{ calls []string }

func (spy *netSpy) Fetch(
	context.Context,
	witnet.Request,
) (
	result witabi.Result[witnet.Response, wittypes.Error],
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
			_, err := ctxNet{resolve: scope.From}.Fetch(ctx, *new(witnet.Request))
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
