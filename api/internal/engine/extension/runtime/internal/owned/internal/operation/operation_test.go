package operation

import (
	"context"
	"testing"

	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"

	"github.com/stretchr/testify/require"
)

func dropOperation(
	ctx context.Context,
	_ *ledgerFake,
	operation witoperations.Operation,
) (
	err error,
) {
	return operation.Drop(ctx)
}

func releaseOperations(
	ctx context.Context,
	set *ledgerFake,
	_ witoperations.Operation,
) (
	err error,
) {
	return set.ReleaseAll(ctx)
}

func TestOwnedOperation(t *testing.T) {
	tests := []struct {
		name string
		act  func(context.Context, *ledgerFake, witoperations.Operation) error
	}{
		{name: "drop forgets the operation", act: dropOperation},
		{name: "release drops the operation", act: releaseOperations},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			set := newLedger()
			fake := &operationFake{}
			result, err := Wrap(operationsFake{operation: fake}, set).Start(ctx, "kind", "label", nil, nil)
			require.NoError(t, err)
			require.NoError(t, tt.act(ctx, set, result.Ok))
			require.False(t, set.Held())
			require.Equal(t, 1, fake.drops)
		})
	}
}
