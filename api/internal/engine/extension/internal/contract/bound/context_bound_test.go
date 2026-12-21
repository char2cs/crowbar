package bound_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
)

func TestBindCarriesTheCallContextToImports(t *testing.T) {
	built := newContract().Action(sampleCall(), origin.User())

	got, found := bound.Bound(bound.Bind(context.Background(), built))

	require.True(t, found)
	require.Equal(t, built, got)
}

func TestBoundIsAbsentOnAnUnboundContext(t *testing.T) {
	_, found := bound.Bound(context.Background())

	require.False(t, found)
}
