package system

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type fsSpy struct{ calls []string }

func (spy *fsSpy) Read(
	context.Context,
	string,
	uint64,
	uint32,
) (
	result witabi.Result[[]uint8, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Read")
	return result, nil
}

func (spy *fsSpy) Write(
	context.Context,
	string,
	[]uint8,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Write")
	return result, nil
}

func (spy *fsSpy) List(
	context.Context,
	string,
) (
	result witabi.Result[[]witfs.Entry, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "List")
	return result, nil
}

func (spy *fsSpy) Stat(
	context.Context,
	string,
) (
	result witabi.Result[witfs.Entry, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Stat")
	return result, nil
}

func (spy *fsSpy) Remove(
	context.Context,
	string,
	witfs.Depth,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Remove")
	return result, nil
}

func (spy *fsSpy) Rename(
	context.Context,
	string,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Rename")
	return result, nil
}

func (spy *fsSpy) Mkdir(
	context.Context,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Mkdir")
	return result, nil
}

func TestCtxFsForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Read", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: scope.From}.Read(ctx, "", 0, 0)
			return err
		}},
		{name: "Write", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: scope.From}.Write(ctx, "", nil)
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: scope.From}.List(ctx, "")
			return err
		}},
		{name: "Stat", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: scope.From}.Stat(ctx, "")
			return err
		}},
		{name: "Remove", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: scope.From}.Remove(ctx, "", *new(witfs.Depth))
			return err
		}},
		{name: "Rename", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: scope.From}.Rename(ctx, "", "")
			return err
		}},
		{name: "Mkdir", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: scope.From}.Mkdir(ctx, "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &fsSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Fs: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
