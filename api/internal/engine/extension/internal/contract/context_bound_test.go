package contract_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

func TestBindCarriesTheCallContextToImports(t *testing.T) {
	built := newContract().Action(sampleCall(), origin.UserOrigin())

	got, found := contract.Bound(contract.Bind(context.Background(), built))

	require.True(t, found)
	require.Equal(t, built, got)
}

func TestBoundIsAbsentOnAnUnboundContext(t *testing.T) {
	_, found := contract.Bound(context.Background())

	require.False(t, found)
}
