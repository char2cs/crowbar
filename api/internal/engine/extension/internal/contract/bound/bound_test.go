package bound_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
)

func TestBindCarriesTheCallContextToImports(t *testing.T) {
	built := scopetest.NewContract().Action(scopetest.SampleCall(), domain.UserOrigin())

	got, found := bound.Bound(bound.Bind(context.Background(), built))

	require.True(t, found)
	require.Equal(t, built, got)
}

func TestBoundIsAbsentOnAnUnboundContext(t *testing.T) {
	_, found := bound.Bound(context.Background())

	require.False(t, found)
}
