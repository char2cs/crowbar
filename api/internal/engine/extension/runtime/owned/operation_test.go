package owned

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

func dropOperation(
	ctx context.Context,
	_ *handleSet,
	operation wit.OperationsOperation,
) (
	err error,
) {
	return operation.Drop(ctx)
}

func releaseOperations(
	ctx context.Context,
	set *handleSet,
	_ wit.OperationsOperation,
) (
	err error,
) {
	return set.ReleaseAll(ctx)
}

func TestOwnedOperation(t *testing.T) {
	tests := []struct {
		name string
		act  func(context.Context, *handleSet, wit.OperationsOperation) error
	}{
		{name: "drop forgets the operation", act: dropOperation},
		{name: "release drops the operation", act: releaseOperations},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			set := New()
			fake := &operationFake{}
			result, err := set.Wrap(wit.Imports{Operations: operationsFake{operation: fake}}).Operations.Start(ctx, "kind", "label", nil, nil)
			require.NoError(t, err)
			require.NoError(t, tt.act(ctx, set, result.Ok))
			require.Empty(t, set.live)
			require.Equal(t, 1, fake.drops)
		})
	}
}
