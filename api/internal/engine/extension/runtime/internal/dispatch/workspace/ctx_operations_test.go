package workspace

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type operationsSpy struct{ calls []string }

func (spy *operationsSpy) Start(
	context.Context,
	string,
	string,
	*string,
	*string,
) (
	result witabi.Result[witoperations.Operation, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Start")
	return result, nil
}

func TestCtxOperationsForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Start", call: func(ctx context.Context) error {
			_, err := ctxOperations{resolve: scope.From}.Start(ctx, "", "", nil, nil)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &operationsSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Operations: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
