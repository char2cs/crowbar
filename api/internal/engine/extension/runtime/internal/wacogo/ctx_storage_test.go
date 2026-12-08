package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type storageSpy struct{ calls []string }

func (spy *storageSpy) Get(
	context.Context,
	string,
) (
	result Result[*StorageEntry, Error],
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
	result Result[uint64, Error],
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
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Delete")
	return result, nil
}

func (spy *storageSpy) Batch(
	context.Context,
	[]StorageOp,
) (
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Batch")
	return result, nil
}

func (spy *storageSpy) List(
	context.Context,
	string,
) (
	result Result[[]string, Error],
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
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "BlobPut")
	return result, nil
}

func (spy *storageSpy) BlobGet(
	context.Context,
	string,
) (
	result Result[*[]uint8, Error],
	err error,
) {
	spy.calls = append(spy.calls, "BlobGet")
	return result, nil
}

func (spy *storageSpy) BlobDelete(
	context.Context,
	string,
) (
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "BlobDelete")
	return result, nil
}

func (spy *storageSpy) BlobList(
	context.Context,
	string,
) (
	result Result[[]string, Error],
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
			_, err := ctxStorage{resolve: importsFrom}.Get(ctx, "")
			return err
		}},
		{name: "Set", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: importsFrom}.Set(ctx, "", nil, nil)
			return err
		}},
		{name: "Delete", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: importsFrom}.Delete(ctx, "", nil)
			return err
		}},
		{name: "Batch", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: importsFrom}.Batch(ctx, nil)
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: importsFrom}.List(ctx, "")
			return err
		}},
		{name: "BlobPut", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: importsFrom}.BlobPut(ctx, "", nil)
			return err
		}},
		{name: "BlobGet", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: importsFrom}.BlobGet(ctx, "")
			return err
		}},
		{name: "BlobDelete", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: importsFrom}.BlobDelete(ctx, "")
			return err
		}},
		{name: "BlobList", call: func(ctx context.Context) error {
			_, err := ctxStorage{resolve: importsFrom}.BlobList(ctx, "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &storageSpy{}
			ctx := WithImports(context.Background(), Imports{Storage: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
