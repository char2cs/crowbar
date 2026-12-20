package state

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type storageSpy struct{ calls []string }

func (spy *storageSpy) Get(
	context.Context,
	string,
) (
	result witabi.Result[*witstorage.Entry, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Get")
	return result, nil
}

func (spy *storageSpy) Set(
	context.Context,
	string,
	[]uint8,
	*uint64,
) (
	result witabi.Result[uint64, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Set")
	return result, nil
}

func (spy *storageSpy) Delete(
	context.Context,
	string,
	*uint64,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Delete")
	return result, nil
}

func (spy *storageSpy) Batch(
	context.Context,
	[]witstorage.Op,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "Batch")
	return result, nil
}

func (spy *storageSpy) List(
	context.Context,
	string,
) (
	result witabi.Result[[]string, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "List")
	return result, nil
}

func (spy *storageSpy) BlobPut(
	context.Context,
	string,
	[]uint8,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "BlobPut")
	return result, nil
}

func (spy *storageSpy) BlobGet(
	context.Context,
	string,
) (
	result witabi.Result[*[]uint8, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "BlobGet")
	return result, nil
}

func (spy *storageSpy) BlobDelete(
	context.Context,
	string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "BlobDelete")
	return result, nil
}

func (spy *storageSpy) BlobList(
	context.Context,
	string,
) (
	result witabi.Result[[]string, wittypes.Error],
	err error,
) {
	spy.calls = append(spy.calls, "BlobList")
	return result, nil
}

func TestCtxStorageForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Get", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: scope.From}.Get(ctx, "")
			return err
		}},
		{name: "Set", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: scope.From}.Set(ctx, "", nil, nil)
			return err
		}},
		{name: "Delete", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: scope.From}.Delete(ctx, "", nil)
			return err
		}},
		{name: "Batch", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: scope.From}.Batch(ctx, nil)
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: scope.From}.List(ctx, "")
			return err
		}},
		{name: "BlobPut", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: scope.From}.BlobPut(ctx, "", nil)
			return err
		}},
		{name: "BlobGet", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: scope.From}.BlobGet(ctx, "")
			return err
		}},
		{name: "BlobDelete", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: scope.From}.BlobDelete(ctx, "")
			return err
		}},
		{name: "BlobList", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: scope.From}.BlobList(ctx, "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &storageSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Storage: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
