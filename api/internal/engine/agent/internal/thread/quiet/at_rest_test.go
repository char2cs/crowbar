package quiet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

func TestAtRest(t *testing.T) {
	move := step{kind: ledgerrow.KindMove, body: runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"}}
	tests := []struct {
		name  string
		steps []step
		want  bool
	}{
		{name: "an empty thread", want: true},
		{name: "a running turn", steps: []step{began()}},
		{name: "a queued move", steps: []step{move}},
		{name: "a command left running", steps: []step{began(), command()}},
		{name: "a message not yet taken", steps: []step{sent()}},
		{name: "a turn a helper's end has yet to start", steps: []step{{kind: ledgerrow.KindTurnOwed, body: turn.Owed{Owed: true}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, quiet.AtRest(world{steps: tc.steps}.State(t)))
		})
	}
}
