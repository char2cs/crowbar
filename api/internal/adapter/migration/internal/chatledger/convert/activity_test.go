package convert_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

func TestConvertChat_ToolsKeepTheirBlobRefsAndScopes(t *testing.T) {
	res := Convert(t, ledgercorpus.ChatA(), ledgercorpus.Nobody)

	tools := ledgercorpus.RowsOf(res, ledgerrow.KindToolCall)
	require.Len(t, tools, 4)
	pre, post := ledgercorpus.Body[ledgertool.Call](t, tools[0]), ledgercorpus.Body[ledgertool.Call](t, tools[1])
	assert.Equal(t, ledgertool.Call{
		ToolID: "t-1", Phase: ledgertool.Pre, Name: "Read", Kind: "read",
		Locations: []ledgertool.Location{{Path: "/w/a.go", Line: 3}}, InputRef: "req/t-1",
	}, pre)
	assert.Equal(t, ledgertool.Call{
		ToolID: "t-1", Phase: ledgertool.Post, Name: "Read", Kind: "read", ResultRef: "res/t-1", Status: "ok", DurationMS: 40,
	}, post)
	assert.Equal(t, convert.TurnID("chat-a", "req-1"), tools[0].TurnID, "an open reply's id names its runner's turn")
	assert.Empty(t, tools[0].Scope)
	nested := ledgercorpus.Body[ledgertool.Call](t, tools[3])
	assert.Equal(t, ledgertool.Fail, nested.Phase)
	assert.Equal(t, "res/t-2", nested.ResultRef)
	assert.Equal(t, "sa-1", tools[2].Scope, "a subagent's call is in its scope")
	assert.Equal(t, convert.TurnID("chat-a", "u-2"), tools[2].TurnID, "in the turn that spawned the subagent")
}

func TestConvertChat_AToolNoTurnHoldsIsSkipped(t *testing.T) {
	in := ledgercorpus.ChatA()
	in.Tools[0].TurnID = "msg-gone"

	res := Convert(t, in, ledgercorpus.Nobody)

	assert.Contains(t, res.Skipped, "tool t-1: no turn of the chat holds it")
	assert.Len(t, ledgercorpus.RowsOf(res, ledgerrow.KindToolCall), 2)
}

func TestConvertChat_ASubagentUnderTheIDItsReplyOpenedWithIsInThatTurn(t *testing.T) {
	in := ledgercorpus.ChatA()
	in.Subagents[0].TurnID = "turn-chat-a-5"
	gone := ledgercorpus.ChatA()
	gone.Subagents[0].TurnID = "turn-chat-a-99"
	gone.Subagents = gone.Subagents[:1]

	res := Convert(t, in, ledgercorpus.Nobody)

	assert.Empty(t, res.Skipped)
	assert.Equal(t, Convert(t, ledgercorpus.ChatA(), ledgercorpus.Nobody).Rows, res.Rows, "the turn running at its seq, as msg-2 is")
	assert.Equal(t, convert.TurnID("chat-a", "h-1"), ledgercorpus.RowsOf(Convert(t, gone, ledgercorpus.Nobody), ledgerrow.KindSubagent)[0].TurnID,
		"past every record's seq: the turn the last one is in")
}

func TestConvertChat_AnUnendedSubagentIsInterrupted(t *testing.T) {
	res := Convert(t, ledgercorpus.ChatA(), ledgercorpus.Nobody)

	st := fold(res)
	assert.Empty(t, st.Subagents(), "a resting chat has no live subagent")
	stops := bodies[ledgersubagent.Body](t, res, ledgerrow.KindSubagent)
	assert.Equal(t, ledgersubagent.Body{Phase: ledgersubagent.Stop, Result: "found it"}, stops[1],
		"one that ended is done, its last reply its result")
	assert.Equal(t, ledgersubagent.Body{Phase: ledgersubagent.Stop, Status: string(ledgersubagent.Interrupted)}, stops[3],
		"one that never ended stops when its turn does")
	var unended ledgerrow.Row
	for _, r := range ledgercorpus.RowsOf(res, ledgerrow.KindSubagent) {
		if r.Scope == "sa-2" {
			unended = r
		}
	}
	end := ledgercorpus.RowsOf(res, ledgerrow.KindTurnEnded)[2]
	assert.Equal(t, end.At, unended.At)
	assert.Less(t, unended.Seq, end.Seq)
}

func Convert(
	t *testing.T,
	in chat.Chat,
	owner chatimport.Owner,
) chatimport.Result {
	t.Helper()
	res, err := convert.Chat(in, owner)
	require.NoError(t, err)
	return res
}
