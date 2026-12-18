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

type threadsSpy struct{ calls []string }

func (spy *threadsSpy) Create(
	context.Context,
	wittypes.ThreadSpec,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Create")
	return result, nil
}

func (spy *threadsSpy) List(
	context.Context,
	string,
) (
	result witabi.Result[[]wittypes.ThreadInfo, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "List")
	return result, nil
}

func (spy *threadsSpy) Move(
	context.Context,
	string,
	string,
	*string,
	*string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Move")
	return result, nil
}

func (spy *threadsSpy) Get(
	context.Context,
	string,
) (
	result witabi.Result[wittypes.ThreadInfo, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Get")
	return result, nil
}

func (spy *threadsSpy) Post(
	context.Context,
	string,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Post")
	return result, nil
}

func (spy *threadsSpy) Delete(
	context.Context,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Delete")
	return result, nil
}

func TestCtxThreadsForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Create", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: scope.From}.Create(ctx, *new(wittypes.ThreadSpec))
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: scope.From}.List(ctx, "")
			return err
		}},
		{name: "Move", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: scope.From}.Move(ctx, "", "", nil, nil)
			return err
		}},
		{name: "Get", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: scope.From}.Get(ctx, "")
			return err
		}},
		{name: "Post", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: scope.From}.Post(ctx, "", "")
			return err
		}},
		{name: "Delete", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: scope.From}.Delete(ctx, "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &threadsSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Threads: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
