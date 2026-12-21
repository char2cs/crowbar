package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

func descend(
	path []extension.ID,
) (
	chain contract.ContextChain,
	err error,
) {
	for _, extension := range path {
		chain, err = chain.Descend(extension)
		if err != nil {
			return chain, err
		}
	}
	return chain, nil
}

func TestChainDescendAllowsDistinctHopsUpToTheCap(t *testing.T) {
	tests := []struct {
		name  string
		path  []extension.ID
		depth int
	}{
		{name: "first hop", path: []extension.ID{"a"}, depth: 1},
		{name: "four distinct hops", path: []extension.ID{"a", "b", "c", "d"}, depth: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chain, err := descend(tt.path)

			require.NoError(t, err)
			require.Equal(t, tt.depth, chain.Depth())
		})
	}
}

func TestChainDescendRefusesLoops(t *testing.T) {
	tests := []struct {
		name  string
		path  []extension.ID
		depth int
	}{
		{name: "fifth hop hits the depth cap", path: []extension.ID{"a", "b", "c", "d", "e"}, depth: 4},
		{name: "same extension twice", path: []extension.ID{"a", "b", "a"}, depth: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chain, err := descend(tt.path)

			var denied verdict.Denied
			require.ErrorAs(t, err, &denied)
			require.ErrorIs(t, err, verdict.ErrDenied)
			require.Equal(t, verdict.Refused{Reason: "loop"}, denied.Denial)
			require.Equal(t, tt.depth, chain.Depth())
		})
	}
}
