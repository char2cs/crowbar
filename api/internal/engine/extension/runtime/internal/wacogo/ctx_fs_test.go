package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type fsSpy struct{ calls []string }

func (spy *fsSpy) Read(
	context.Context,
	string,
	uint64,
	uint32,
) (
	result Result[[]uint8, Error],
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
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Write")
	return result, nil
}

func (spy *fsSpy) List(
	context.Context,
	string,
) (
	result Result[[]FsEntry, Error],
	err error,
) {
	spy.calls = append(spy.calls, "List")
	return result, nil
}

func (spy *fsSpy) Stat(
	context.Context,
	string,
) (
	result Result[FsEntry, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Stat")
	return result, nil
}

func (spy *fsSpy) Remove(
	context.Context,
	string,
	FsDepth,
) (
	result Result[Unit, Error],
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
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Rename")
	return result, nil
}

func (spy *fsSpy) Mkdir(
	context.Context,
	string,
) (
	result Result[Unit, Error],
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
			_, err := ctxFs{resolve: importsFrom}.Read(ctx, "", 0, 0)
			return err
		}},
		{name: "Write", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: importsFrom}.Write(ctx, "", nil)
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: importsFrom}.List(ctx, "")
			return err
		}},
		{name: "Stat", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: importsFrom}.Stat(ctx, "")
			return err
		}},
		{name: "Remove", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: importsFrom}.Remove(ctx, "", *new(FsDepth))
			return err
		}},
		{name: "Rename", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: importsFrom}.Rename(ctx, "", "")
			return err
		}},
		{name: "Mkdir", call: func(ctx context.Context) error {
			_, err := ctxFs{resolve: importsFrom}.Mkdir(ctx, "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &fsSpy{}
			ctx := WithImports(context.Background(), Imports{Fs: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
