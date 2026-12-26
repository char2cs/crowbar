package workspace

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type spacesSpy struct{ calls []string }

func (spy *spacesSpy) Get(
	context.Context,
	string,
) (
	result witabi.Result[wittypes.SpaceInfo, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Get")
	return result, nil
}

func (spy *spacesSpy) List(
	context.Context,
) (
	result []wittypes.SpaceInfo,
	err error,
) {
	spy.calls = append(spy.calls, "List")
	return result, nil
}

func TestCtxSpacesForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Get", call: func(ctx context.Context) error {
			_, err := ctxSpaces{resolve: scope.From}.Get(ctx, "")
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxSpaces{resolve: scope.From}.List(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &spacesSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Spaces: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
