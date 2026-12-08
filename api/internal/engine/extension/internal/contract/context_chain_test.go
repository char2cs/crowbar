package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func descend(
	path []domain.ExtensionID,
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
		path  []domain.ExtensionID
		depth int
	}{
		{name: "first hop", path: []domain.ExtensionID{"a"}, depth: 1},
		{name: "four distinct hops", path: []domain.ExtensionID{"a", "b", "c", "d"}, depth: 4},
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
		path  []domain.ExtensionID
		depth int
	}{
		{name: "fifth hop hits the depth cap", path: []domain.ExtensionID{"a", "b", "c", "d", "e"}, depth: 4},
		{name: "same extension twice", path: []domain.ExtensionID{"a", "b", "a"}, depth: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chain, err := descend(tt.path)

			var denied model.Denied
			require.ErrorAs(t, err, &denied)
			require.ErrorIs(t, err, model.ErrDenied)
			require.Equal(t, model.Refused{Reason: "loop"}, denied.Denial)
			require.Equal(t, tt.depth, chain.Depth())
		})
	}
}
