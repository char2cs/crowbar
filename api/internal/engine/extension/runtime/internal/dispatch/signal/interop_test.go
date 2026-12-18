package signal

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witinterop "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/interop"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type interopSpy struct{ calls []string }

func (spy *interopSpy) Call(
	context.Context,
	string,
	string,
	string,
) (
	result witabi.Result[string, wittypes.Error],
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
	result []witinterop.Entry,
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
			_, err := ctxInterop{resolve: scope.From}.Call(ctx, "", "", "")
			return err
		}},
		{name: "Available", call: func(ctx context.Context) error {
			_, err := ctxInterop{resolve: scope.From}.Available(ctx, "")
			return err
		}},
		{name: "Catalogue", call: func(ctx context.Context) error {
			_, err := ctxInterop{resolve: scope.From}.Catalogue(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &interopSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Interop: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
