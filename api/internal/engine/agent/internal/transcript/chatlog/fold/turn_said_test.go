package fold_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func TestReadsTurnsAReplyIsSaidWhereItBeganWithItsTurnsEffort(t *testing.T) {
	b := &RowBook{T: t}
	b.Open("T1", "go")
	b.Add(ledgerrow.KindAssistantText, "T1", "", ledgermessage.AssistantText{MessageID: "m1", Index: 0, Text: "par"})
	b.Open("T2", "and then")
	b.Add(ledgerrow.KindAssistantText, "T1", "", ledgermessage.AssistantText{MessageID: "m1", Index: 1, Final: true, Text: "tial"})
	b.Say("A", "sub", "nested")
	b.Add(modelledger.KindTurnEnded, "T1", "", ledgerturn.Ended{Status: "done", RunnerID: "run-1", Effort: "high"})

	got := b.Turns()

	require.Len(t, got, 3)
	assert.Equal(t, []string{"go", "partial", "and then"}, []string{got[0].Text, got[1].Text, got[2].Text})
	assert.Equal(t, "msg-m1", got[1].ID)
	assert.Equal(t, chat.TurnRoleAssistant, got[1].Role)
	assert.Equal(t, "high", got[1].Effort)
}
