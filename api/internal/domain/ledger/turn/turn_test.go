package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func TestTurn_Names(t *testing.T) {
	cases := []struct {
		name     string
		turn     turn.Turn
		provider string
		names    bool
	}{
		{"no provider turn asked", turn.Turn{ProviderTurnID: "p1"}, "", true},
		{"no provider turn recorded", turn.Turn{}, "p1", true},
		{"the same provider turn", turn.Turn{ProviderTurnID: "p1"}, "p1", true},
		{"another provider turn", turn.Turn{ProviderTurnID: "p1"}, "p2", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.names, tc.turn.Names(tc.provider))
		})
	}
}
