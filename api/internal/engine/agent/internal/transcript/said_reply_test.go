package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestMap_AReplyWithNothingStreamedIsTheTurnsReply(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")

	rows, _ := c.mapped(model.CanonicalEvent{
		Kind: model.HookTurnStop, Message: "done", TurnStatus: "interrupted",
	}, hooksSource())

	assert.Equal(t, ledger.ReplyID(turnID), bodyOf[ledger.AssistantText](t, rows[0]).MessageID)
	assert.Equal(t, string(ledger.TurnStatusInterrupted), bodyOf[ledger.TurnEnded](t, rows[1]).Status)
}
