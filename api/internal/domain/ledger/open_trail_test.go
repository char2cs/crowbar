package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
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

func TestOpenTrail_WantsTheFailureThatStoppedTheQueue(t *testing.T) {
	rows := sequenced(t,
		crowbarPrompt(t, "failed", "a", "T1"),
		queuedPrompt(t, "q1"),
		row(t, ledgerrow.KindPromptSettled, "", prompt.Settled{RequestID: "failed", Reason: prompt.ReasonNotStarted}),
	)

	trail := ledger.Fold("c1", rows).OpenTrail()

	assert.True(t, trail.Wants(rows[2]))
}

func TestOpenTrail_WantsTheQueueAndWhyItIsHeld(t *testing.T) {
	rows := sequenced(t,
		queuedPrompt(t, "gone"),
		queuedPrompt(t, "q1"),
		row(t, ledgerrow.KindPromptSettled, "", prompt.Settled{RequestID: "gone", Reason: prompt.ReasonRetracted}),
		row(t, ledgerrow.KindQueue, "", queue.Hold{Phase: queue.Held}),
	)

	trail := ledger.Fold("c1", rows).OpenTrail()

	assert.False(t, trail.Wants(rows[0]))
	assert.True(t, trail.Wants(rows[1]))
	assert.True(t, trail.Wants(rows[3]))
}
