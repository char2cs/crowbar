package stop_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_AReplyWithNothingStreamedIsTheTurnsReply(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")

	rows, _ := c.Mapped(canonical.Event{
		Kind: canonical.HookTurnStop, Message: "done", TurnStatus: "interrupted",
	}, mapfix.HooksSource())

	assert.Equal(t, ledger.ReplyID(turnID), mapfix.BodyOf[ledger.AssistantText](t, rows[0]).MessageID)
	assert.Equal(t, string(prompt.TurnStatusInterrupted), mapfix.BodyOf[ledger.TurnEnded](t, rows[1]).Status)
}
