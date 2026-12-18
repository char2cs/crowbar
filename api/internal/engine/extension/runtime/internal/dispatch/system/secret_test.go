package system

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type secretSpy struct{ calls []string }

func (spy *secretSpy) Get(
	context.Context,
	string,
) (
	result witabi.Result[*string, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Get")
	return result, nil
}

func (spy *secretSpy) Set(
	context.Context,
	string,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Set")
	return result, nil
}

func (spy *secretSpy) Delete(
	context.Context,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Delete")
	return result, nil
}

func TestCtxSecretForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Get", call: func(ctx context.Context) error {
			_, err := ctxSecret{resolve: scope.From}.Get(ctx, "")
			return err
		}},
		{name: "Set", call: func(ctx context.Context) error {
			_, err := ctxSecret{resolve: scope.From}.Set(ctx, "", "")
			return err
		}},
		{name: "Delete", call: func(ctx context.Context) error {
			_, err := ctxSecret{resolve: scope.From}.Delete(ctx, "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &secretSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Secret: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
