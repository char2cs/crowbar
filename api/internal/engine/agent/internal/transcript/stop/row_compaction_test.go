package stop_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_ACompactionTurnStopEndsTheCompactionNotTheTurn(
	t *testing.T,
) {
	for _, kind := range []string{canonical.HookTurnStop, canonical.HookTurnFailed} {
		t.Run(kind, func(
			t *testing.T,
		) {
			c := mapfix.LiveChatRows(t)
			c.Mapped(canonical.Event{Kind: canonical.HookCompactPre, TurnID: "compact-1"}, mapfix.HooksSource())

			rows, _ := c.Mapped(canonical.Event{Kind: kind, TurnID: "compact-1", Message: "x"}, mapfix.HooksSource())

			require.Equal(t, []modelledger.Kind{modelledger.KindMarker}, mapfix.Kinds(rows))
			assert.Equal(t, ledger.MarkerCompactionEnded, mapfix.BodyOf[session.Marker](t, rows[0]).Kind)
		})
	}
}

func TestMap_ACompactionIsMarkedOnce(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")
	s := mapfix.HooksSource()
	s.Manual = true

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPre}, s)
	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, session.Marker{Kind: session.MarkerCompactionStarted, Detail: "manual"}, mapfix.BodyOf[session.Marker](t, rows[0]))
	again, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPre}, s)
	assert.Empty(t, again)

	rows, _ = c.Mapped(canonical.Event{
		Kind:      canonical.HookCompactPost,
		Interrupt: &canonical.InterruptEvent{Detail: "auto"},
	}, mapfix.HooksSource())
	assert.Equal(t, session.Marker{Kind: ledger.MarkerCompactionEnded, Detail: "auto"}, mapfix.BodyOf[session.Marker](t, rows[0]))
	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPost}, mapfix.HooksSource())
	assert.Empty(t, none, "an end of nothing open repeats one recorded")
}

func TestMap_ACompactionSpendsOnlyThePromptThatAskedForIt(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Commit(
		mapfix.CrowbarPrompt(t, "asked", "/shrink", prompt.DeliveryRestart),
		mapfix.CrowbarPrompt(t, "typed", "also check the tests", prompt.DeliveryType),
		mapfix.CrowbarPrompt(t, "queued", "hello", prompt.DeliveryRestart),
	)
	s := mapfix.HooksSource()
	s.CompactCommand = "/shrink"

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPre}, s)

	require.Equal(t, []modelledger.Kind{modelledger.KindMarker, ledger.KindPromptSettled}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.PromptSettled{RequestID: "asked", Consumed: true, Reason: prompt.ReasonProviderBuiltin},
		mapfix.BodyOf[ledger.PromptSettled](t, rows[1]))
}

func TestMap_ARunnerThatIsNotLiveOpensNoCompaction(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	s := mapfix.HooksSource()
	s.RunnerID = "run-0"

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPre}, s)

	assert.Empty(t, rows)
}
