package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type secretSpy struct{ calls []string }

func (spy *secretSpy) Get(
	context.Context,
	string,
) (
	result Result[*string, Error],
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
	result Result[Unit, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Set")
	return result, nil
}

func (spy *secretSpy) Delete(
	context.Context,
	string,
) (
	result Result[Unit, Error],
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
			_, err := ctxSecret{resolve: importsFrom}.Get(ctx, "")
			return err
		}},
		{name: "Set", call: func(ctx context.Context) error {
			_, err := ctxSecret{resolve: importsFrom}.Set(ctx, "", "")
			return err
		}},
		{name: "Delete", call: func(ctx context.Context) error {
			_, err := ctxSecret{resolve: importsFrom}.Delete(ctx, "")
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &secretSpy{}
			ctx := WithImports(context.Background(), Imports{Secret: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
