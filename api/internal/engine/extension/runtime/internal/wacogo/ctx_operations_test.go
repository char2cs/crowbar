package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type operationsSpy struct{ calls []string }

func (spy *operationsSpy) Start(
	context.Context,
	string,
	string,
	*string,
	*string,
) (
	result Result[OperationsOperation, Error],
	err error,
) {
	spy.calls = append(spy.calls, "Start")
	return result, nil
}

func TestCtxOperationsForwardsToTheImportsOnTheContext(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "Start", call: func(ctx context.Context) error {
			_, err := ctxOperations{resolve: importsFrom}.Start(ctx, "", "", nil, nil)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &operationsSpy{}
			ctx := WithImports(context.Background(), Imports{Operations: spy})
			require.NoError(t, tt.call(ctx))
			require.Equal(t, []string{tt.name}, spy.calls)
		})
	}
}
