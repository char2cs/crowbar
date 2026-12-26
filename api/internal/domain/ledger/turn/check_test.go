package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name   string
		kind   row.Kind
		turnID string
		body   any
		ok     bool
	}{
		{"a started turn", row.KindTurnStarted, "T1", turn.Started{}, true},
		{"a started turn without its id", row.KindTurnStarted, "", turn.Started{}, false},
		{"a done turn", row.KindTurnEnded, "T1", turn.Ended{Status: string(turn.StatusDone)}, true},
		{"an interrupted turn", row.KindTurnEnded, "T1", turn.Ended{Status: string(turn.StatusInterrupted)}, true},
		{"an end that is no end", row.KindTurnEnded, "T1", turn.Ended{Status: string(turn.StatusFailed)}, false},
		{"a failed turn with a reason", row.KindTurnFailed, "T1", turn.Failed{Reason: "boom"}, true},
		{"a failed turn without a reason", row.KindTurnFailed, "T1", turn.Failed{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(tc.kind, tc.turnID, "", tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, turn.Check(entry) == nil)
		})
	}
}
