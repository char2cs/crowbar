package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
)

func TestMap_AnInjectedPromptIsHarnessNotUser(
	t *testing.T,
) {
	c := LiveChatRows(t)
	s := HooksSource()
	s.Prompt = ingest.Prompt{Text: "a subagent finished", Origin: ledgerprompt.OriginHarness}

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt}, s)

	require.Equal(t, []modelledger.Kind{modelledger.KindUserMessage, modelledger.KindTurnStarted}, Kinds(rows))
	assert.Equal(t, ledgerprompt.OriginHarness, BodyOf[prompt.UserMessage](t, rows[0]).Origin)

	c2 := LiveChatRows(t)
	rows, _ = c2.Mapped(canonical.Event{Kind: canonical.HookUserPrompt}, HooksSource())
	assert.Equal(t, []modelledger.Kind{modelledger.KindTurnStarted}, Kinds(rows), "Crowbar's own context alone is nobody's words")
}
