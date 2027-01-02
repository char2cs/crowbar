package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
)

func TestOpenTrail_WantsWhereWhatIsStillOpenBegan(t *testing.T) {
	rows := sequenced(t,
		crowbarPrompt(t, "r1", "go", ""),
		turnStart(t, "T1"),
		shellRow(t, ledgershell.Body{ShellID: "x", Phase: ledgershell.Start}),
		ask(t, ledgerask.Ask{AskID: "a1", Kind: "tool_permission", Answerable: true}),
		finalText(t, 0, "said"),
	)

	trail := ledger.Fold("c1", rows).OpenTrail()
	var wanted []int64
	for _, r := range rows {
		if trail.Wants(r) {
			wanted = append(wanted, r.Seq)
		}
	}

	assert.Equal(t, []int64{1, 2, 3, 4}, wanted)
	assert.Equal(t, []string{"", "T1"}, trail.Turns())
}

func TestOpenTrail_AChatAtRestHangsOnNothing(t *testing.T) {
	assert.True(t, ledger.State{}.OpenTrail().Complete())
}
