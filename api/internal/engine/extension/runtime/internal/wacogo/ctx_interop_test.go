package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type interopSpy struct{ calls []string }

func (spy *interopSpy) Call(
	context.Context,
	string,
	string,
	string,
) (
	result Result[string, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Call")
	return result, nil
}

func (spy *interopSpy) Available(
	context.Context,
	string,
) (
	result bool,
	err error,
) {
	spy.calls = append(spy.calls, "Available")
	return result, nil
}

func (spy *interopSpy) Catalogue(
	context.Context,
) (
	result []InteropEntry,
	err error,
) {
	spy.calls = append(spy.calls, "Catalogue")
	return result, nil
}

func TestCtxInteropForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Call", call: func(ctx context.Context) error {
			_, err := ctxInterop{resolve: importsFrom}.Call(ctx, "", "", "")
			return err
		}},
		{name: "Available", call: func(ctx context.Context) error {
			_, err := ctxInterop{resolve: importsFrom}.Available(ctx, "")
			return err
		}},
		{name: "Catalogue", call: func(ctx context.Context) error {
			_, err := ctxInterop{resolve: importsFrom}.Catalogue(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &interopSpy{}
			ctx := WithImports(context.Background(), Imports{Interop: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
