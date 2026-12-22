package stop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func TestMap_ATurnStopRecordsEachThoughtWithTheMessageItNames(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	s := HooksSource()
	s.Live = ingest.Unrecorded{
		Answers: []delta.RowDraftText{{TurnID: turnID, ID: "a1", Text: "one"}, {TurnID: turnID, ID: "a2", Text: "two"}},
		Reasoning: []delta.RowDraftText{
			{TurnID: turnID, ID: "a1", Text: "first"},
			{TurnID: turnID, ID: "a2", Text: "second"},
			{TurnID: turnID, ID: "x", Text: "unnamed"},
			{TurnID: "other", ID: "a1", Text: "of another turn"},
		},
	}

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1", Message: "two"}, s)

	require.Equal(t, []modelledger.Kind{
		ledgerrow.KindAssistantText, ledgerrow.KindAssistantText, ledgerrow.KindReasoning, ledgerrow.KindReasoning, modelledger.KindTurnEnded,
	}, Kinds(rows))
	assert.Equal(t, ledgermessage.Reasoning{MessageID: "a1", Text: "first"}, BodyOf[ledgermessage.Reasoning](t, rows[2]))
	assert.Equal(t, ledgermessage.Reasoning{MessageID: "a2", Text: "unnamed"}, BodyOf[ledgermessage.Reasoning](t, rows[3]),
		"a thought naming no message is the last message's, and the newest of them stands")
}
