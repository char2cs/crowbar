package stop_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_ATurnStopRecordsEachThoughtWithTheMessageItNames(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	s := mapfix.HooksSource()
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
		ledger.KindAssistantText, ledger.KindAssistantText, ledger.KindReasoning, ledger.KindReasoning, modelledger.KindTurnEnded,
	}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.Reasoning{MessageID: "a1", Text: "first"}, mapfix.BodyOf[ledger.Reasoning](t, rows[2]))
	assert.Equal(t, ledger.Reasoning{MessageID: "a2", Text: "unnamed"}, mapfix.BodyOf[ledger.Reasoning](t, rows[3]),
		"a thought naming no message is the last message's, and the newest of them stands")
}
