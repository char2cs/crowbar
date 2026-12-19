package contract_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

func TestBoundChain(t *testing.T) {
	grown, err := descend([]extension.ID{"a", "b"})
	require.NoError(t, err)
	tests := []struct {
		name  string
		bind  func(context.Context) context.Context
		depth int
	}{
		{name: "no chain bound is the empty chain", bind: func(ctx context.Context) context.Context { return ctx }, depth: 0},
		{name: "a bound chain is returned", bind: func(ctx context.Context) context.Context { return contract.BindChain(ctx, grown) }, depth: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.bind(context.Background())

			require.Equal(t, tt.depth, contract.BoundChain(ctx).Depth())
		})
	}
}
