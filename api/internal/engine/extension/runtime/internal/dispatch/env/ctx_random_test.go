package env

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type randomSpy struct{ calls []string }

func (spy *randomSpy) GetRandomBytes(
	context.Context,
	uint64,
) (
	result []uint8,
	err error,
) {
	spy.calls = append(spy.calls, "GetRandomBytes")
	return result, nil
}

func (spy *randomSpy) GetRandomU64(
	context.Context,
) (
	result uint64,
	err error,
) {
	spy.calls = append(spy.calls, "GetRandomU64")
	return result, nil
}

func TestCtxRandomForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "GetRandomBytes", call: func(ctx context.Context) error {
			_, err := ctxRandom{resolve: scope.From}.GetRandomBytes(ctx, 0)
			return err
		}},
		{name: "GetRandomU64", call: func(ctx context.Context) error {
			_, err := ctxRandom{resolve: scope.From}.GetRandomU64(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &randomSpy{}
			ctx := scope.With(context.Background(), wit.Imports{Random: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
