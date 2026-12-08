package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestRenderTurnsReadsTextFromLedgerRows(t *testing.T) {
	b := &rowBook{t: t}
	b.open("T1", "what is two and two")
	b.say("", "m1", "four")
	b.add(ledger.KindTurnEnded, "T1", "", ledger.TurnEnded{Status: "done", RunnerID: "run-1"})

	got := transcript.RenderTurns(b.turns())

	assert.Equal(t, "user: what is two and two\n\nassistant (p1): four\n\n", got)
}
