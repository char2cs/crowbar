package boundary_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/boundary"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
)

func TestRootsScopeIsTheSpaceRootAndAllocatedPaths(t *testing.T) {
	tests := []struct {
		name      string
		allocated []string
	}{
		{name: "space root only"},
		{name: "with allocations", allocated: []string{"/crowbar/ext/a", "/crowbar/ext/b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
			call, ok := bound.Bound(h.Ctx())
			require.True(t, ok)

			scope, err := h.Roots(tt.allocated...).Scope(h.Ctx(), call)

			require.NoError(t, err)
			require.Equal(t, broker.Scope{Space: h.Space, Allocated: tt.allocated}, scope)
		})
	}
}

func TestRootsScopeWrapsAnAllocationFailure(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
	call, ok := bound.Bound(h.Ctx())
	require.True(t, ok)
	cause := errors.New("allocation store down")

	_, err := boundary.New(gatetest.ImportOwner, gatetest.NewAllocatedDirs(nil, cause)).Scope(h.Ctx(), call)

	require.ErrorIs(t, err, cause)
}
