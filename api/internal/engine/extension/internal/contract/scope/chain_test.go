package scope_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

func TestChainDescendAllowsDistinctHopsUpToTheCap(t *testing.T) {
	tests := []struct {
		name  string
		path  []domain.ExtensionID
		depth int
	}{
		{name: "first hop", path: []domain.ExtensionID{"a"}, depth: 1},
		{name: "four distinct hops", path: []domain.ExtensionID{"a", "b", "c", "d"}, depth: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chain, err := scopetest.Descend(tt.path)

			require.NoError(t, err)
			require.Equal(t, tt.depth, chain.Depth())
		})
	}
}

func TestChainDescendRefusesLoops(t *testing.T) {
	tests := []struct {
		name  string
		path  []domain.ExtensionID
		depth int
	}{
		{name: "fifth hop hits the depth cap", path: []domain.ExtensionID{"a", "b", "c", "d", "e"}, depth: 4},
		{name: "same extension twice", path: []domain.ExtensionID{"a", "b", "a"}, depth: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chain, err := scopetest.Descend(tt.path)

			var denied verdict.Denied
			require.ErrorAs(t, err, &denied)
			require.ErrorIs(t, err, verdict.ErrDenied)
			require.Equal(t, verdict.Refused{Reason: "loop"}, denied.Denial)
			require.Equal(t, tt.depth, chain.Depth())
		})
	}
}
