package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type netSpy struct{ calls []string }

func (spy *netSpy) Fetch(
	context.Context,
	NetRequest,
) (
	result Result[NetResponse, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Fetch")
	return result, nil
}

func TestCtxNetForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Fetch", call: func(ctx context.Context) error {
			_, err := ctxNet{resolve: importsFrom}.Fetch(ctx, *new(NetRequest))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &netSpy{}
			ctx := WithImports(context.Background(), Imports{Net: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
