package turn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

func TestMap_AnInjectedPromptIsHarnessNotUser(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	s := mapfix.HooksSource()
	s.Prompt = row.Prompt{Text: "a subagent finished", Origin: ledger.OriginHarness}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt}, s)

	require.Equal(t, []ledger.Kind{ledger.KindUserMessage, ledger.KindTurnStarted}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.OriginHarness, mapfix.BodyOf[ledger.UserMessage](t, rows[0]).Origin)

	c2 := mapfix.LiveChatRows(t)
	rows, _ = c2.Mapped(model.CanonicalEvent{Kind: model.HookUserPrompt}, mapfix.HooksSource())
	assert.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, mapfix.Kinds(rows), "Crowbar's own context alone is nobody's words")
}
