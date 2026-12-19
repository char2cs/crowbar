package transcript_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/chat"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestReadsTurnsAReplyIsSaidWhereItBeganWithItsTurnsEffort(t *testing.T) {
	b := &rowBook{t: t}
	b.open("T1", "go")
	b.add(ledger.KindAssistantText, "T1", "", ledger.AssistantText{MessageID: "m1", Index: 0, Text: "par"})
	b.open("T2", "and then")
	b.add(ledger.KindAssistantText, "T1", "", ledger.AssistantText{MessageID: "m1", Index: 1, Final: true, Text: "tial"})
	b.say("A", "sub", "nested")
	b.add(ledger.KindTurnEnded, "T1", "", ledger.TurnEnded{Status: "done", RunnerID: "run-1", Effort: "high"})

	got := b.turns()

	require.Len(t, got, 3)
	assert.Equal(t, []string{"go", "partial", "and then"}, []string{got[0].Text, got[1].Text, got[2].Text})
	assert.Equal(t, "msg-m1", got[1].ID)
	assert.Equal(t, chat.TurnRoleAssistant, got[1].Role)
	assert.Equal(t, "high", got[1].Effort)
}
