package chatlog_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/foldfix"
)

func TestRenderTurnsReadsTextFromLedgerRows(t *testing.T) {
	b := &foldfix.RowBook{T: t}
	b.Open("T1", "what is two and two")
	b.Say("", "m1", "four")
	b.Add(modelledger.KindTurnEnded, "T1", "", ledger.TurnEnded{Status: "done", RunnerID: "run-1"})

	got := chatlog.RenderTurns(b.Turns())

	assert.Equal(t, "user: what is two and two\n\nassistant (p1): four\n\n", got)
}
