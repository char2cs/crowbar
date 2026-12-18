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

func TestMap_AnInjectedPromptIsHarnessNotUser(
	t *testing.T,
) {
	c := liveChatRows(t)
	s := hooksSource()
	s.Prompt = transcript.RowPrompt{Text: "a subagent finished", Origin: ledger.OriginHarness}

	rows, _ := c.mapped(canonical.Event{Kind: hook.UserPrompt}, s)

	require.Equal(t, []ledger.Kind{ledger.KindUserMessage, ledger.KindTurnStarted}, kinds(rows))
	assert.Equal(t, ledger.OriginHarness, bodyOf[ledger.UserMessage](t, rows[0]).Origin)

	c2 := liveChatRows(t)
	rows, _ = c2.mapped(canonical.Event{Kind: hook.UserPrompt}, hooksSource())
	assert.Equal(t, []ledger.Kind{ledger.KindTurnStarted}, kinds(rows), "Crowbar's own context alone is nobody's words")
}
