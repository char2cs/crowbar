package stop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
)

func TestMap_AReplyWithNothingStreamedIsTheTurnsReply(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")

	rows, _ := c.Mapped(canonical.Event{
		Kind: canonical.HookTurnStop, Message: "done", TurnStatus: "interrupted",
	}, HooksSource())

	assert.Equal(t, ledgermessage.ReplyID(turnID), BodyOf[ledgermessage.AssistantText](t, rows[0]).MessageID)
	assert.Equal(t, string(prompt.TurnStatusInterrupted), BodyOf[ledgerturn.Ended](t, rows[1]).Status)
}
