package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestMap_ATurnStopRecordsEachThoughtWithTheMessageItNames(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	s := hooksSource()
	s.Live = transcript.RowUnrecorded{
		Answers: []transcript.RowDraftText{{TurnID: turnID, ID: "a1", Text: "one"}, {TurnID: turnID, ID: "a2", Text: "two"}},
		Reasoning: []transcript.RowDraftText{
			{TurnID: turnID, ID: "a1", Text: "first"},
			{TurnID: turnID, ID: "a2", Text: "second"},
			{TurnID: turnID, ID: "x", Text: "unnamed"},
			{TurnID: "other", ID: "a1", Text: "of another turn"},
		},
	}

	rows, _ := c.mapped(canonical.Event{Kind: hook.TurnStop, TurnID: "pt-1", Message: "two"}, s)

	require.Equal(t, []ledger.Kind{
		ledger.KindAssistantText, ledger.KindAssistantText, ledger.KindReasoning, ledger.KindReasoning, ledger.KindTurnEnded,
	}, kinds(rows))
	assert.Equal(t, ledger.Reasoning{MessageID: "a1", Text: "first"}, bodyOf[ledger.Reasoning](t, rows[2]))
	assert.Equal(t, ledger.Reasoning{MessageID: "a2", Text: "unnamed"}, bodyOf[ledger.Reasoning](t, rows[3]),
		"a thought naming no message is the last message's, and the newest of them stands")
}
