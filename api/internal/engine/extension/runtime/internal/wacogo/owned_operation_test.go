package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func dropOperation(
	ctx context.Context,
	_ *handleSet,
	operation OperationsOperation,
) (
	err error,
) {
	return operation.Drop(ctx)
}

func releaseOperations(
	ctx context.Context,
	set *handleSet,
	_ OperationsOperation,
) (
	err error,
) {
	return set.releaseAll(ctx)
}

func TestOwnedOperation(t *testing.T) {
	tests := []struct {
		name string
		act  func(context.Context, *handleSet, OperationsOperation) error
	}{
		{name: "drop forgets the operation", act: dropOperation},
		{name: "release drops the operation", act: releaseOperations},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			set := newHandleSet()
			fake := &operationFake{}
			result, err := set.wrap(Imports{Operations: operationsFake{operation: fake}}).Operations.Start(ctx, "kind", "label", nil, nil)
			require.NoError(t, err)
			require.NoError(t, tt.act(ctx, set, result.Ok))
			require.Empty(t, set.live)
			require.Equal(t, 1, fake.drops)
		})
	}
}
