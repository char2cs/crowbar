package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
)

func TestMap_AReplyWithNothingStreamedIsTheTurnsReply(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")

	rows, _ := c.mapped(canonical.Event{
		Kind: hook.TurnStop, Message: "done", TurnStatus: "interrupted",
	}, hooksSource())

	assert.Equal(t, ledger.ReplyID(turnID), bodyOf[ledger.AssistantText](t, rows[0]).MessageID)
	assert.Equal(t, string(ledger.TurnStatusInterrupted), bodyOf[ledger.TurnEnded](t, rows[1]).Status)
}
