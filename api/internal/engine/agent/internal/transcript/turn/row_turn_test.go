package turn_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_AnInjectedPromptIsHarnessNotUser(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	s := mapfix.HooksSource()
	s.Prompt = ingest.Prompt{Text: "a subagent finished", Origin: ledger.OriginHarness}

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt}, s)

	require.Equal(t, []modelledger.Kind{modelledger.KindUserMessage, modelledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.OriginHarness, mapfix.BodyOf[prompt.UserMessage](t, rows[0]).Origin)

	c2 := mapfix.LiveChatRows(t)
	rows, _ = c2.Mapped(canonical.Event{Kind: canonical.HookUserPrompt}, mapfix.HooksSource())
	assert.Equal(t, []modelledger.Kind{modelledger.KindTurnStarted}, mapfix.Kinds(rows), "Crowbar's own context alone is nobody's words")
}
