package conversation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
)

func TestKey_TellsThingsOfTheSameNameApart(t *testing.T) {
	keys := []conversation.Key{
		conversation.TurnKey("a"), conversation.PromptKey("a"), conversation.CallKey("a"),
		conversation.AskKey("a"), conversation.ShellKey("a"), conversation.SubagentKey("a"),
		conversation.PlanKey("a"), conversation.MoveKey("a"), conversation.MessageKey("a", "a"),
	}
	distinct := map[conversation.Key]struct{}{}
	for _, key := range keys {
		distinct[key] = struct{}{}
	}

	assert.Len(t, distinct, len(keys))
	assert.NotEqual(t, conversation.MessageKey("a", "b"), conversation.MessageKey("b", "a"))
}
