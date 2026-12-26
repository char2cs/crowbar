package staged_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelectorSet_DividesTheChatOnlyAfterItsFirstTurn(t *testing.T) {
	cases := []struct {
		name  string
		seed  func(*testing.T, *memoryLedger)
		kinds int
	}{
		{"before any turn", func(
			*testing.T,
			*memoryLedger,
		) {
		}, 0},
		{"after a turn", turned, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			tc.seed(t, l)
			before, err := l.State(t.Context(), threadID)
			require.NoError(t, err)

			require.NoError(t, newSelections().selector(&mapping.AliasDescriptor{ID: "claude"}, l).Set(t.Context(), threadID, "m1", "low"))

			after, err := l.State(t.Context(), threadID)
			require.NoError(t, err)
			assert.Equal(t, before.Head()+int64(tc.kinds), after.Head())
		})
	}
}
