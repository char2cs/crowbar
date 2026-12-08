package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type threadsSpy struct{ calls []string }

func (spy *threadsSpy) Create(
	context.Context,
	ThreadSpec,
) (
	result Result[string, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Create")
	return result, nil
}

func (spy *threadsSpy) List(
	context.Context,
	string,
) (
	result Result[[]ThreadInfo, Error],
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
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Move")
	return result, nil
}

func (spy *threadsSpy) Get(
	context.Context,
	string,
) (
	result Result[ThreadInfo, Error],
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
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Post")
	return result, nil
}

func (spy *threadsSpy) Delete(
	context.Context,
	string,
) (
	result Result[Unit, Error],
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
			_, err := ctxThreads{resolve: importsFrom}.Create(ctx, *new(ThreadSpec))
			return err
		}},
		{name: "List", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: importsFrom}.List(ctx, "")
			return err
		}},
		{name: "Move", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: importsFrom}.Move(ctx, "", "", nil, nil)
			return err
		}},
		{name: "Get", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: importsFrom}.Get(ctx, "")
			return err
		}},
		{name: "Post", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: importsFrom}.Post(ctx, "", "")
			return err
		}},
		{name: "Delete", call: func(ctx context.Context) error {
			_, err := ctxThreads{resolve: importsFrom}.Delete(ctx, "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &threadsSpy{}
			ctx := WithImports(context.Background(), Imports{Threads: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
