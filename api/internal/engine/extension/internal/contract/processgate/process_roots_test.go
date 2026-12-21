package processgate_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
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
			h := newHarness(t, http.DefaultClient, memoryVault{})
			call, ok := bound.Bound(h.ctx())
			require.True(t, ok)

			scope, err := h.roots(tt.allocated...).Scope(h.ctx(), call)

			require.NoError(t, err)
			require.Equal(t, tree.Scope{Space: h.space, Allocated: tt.allocated}, scope)
		})
	}
}

func TestRootsScopeWrapsAnAllocationFailure(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})
	call, ok := bound.Bound(h.ctx())
	require.True(t, ok)
	cause := errors.New("allocation store down")

	_, err := processgate.NewProcessRoots(importOwner, allocatedDirs{err: cause}).Scope(h.ctx(), call)

	require.ErrorIs(t, err, cause)
}
