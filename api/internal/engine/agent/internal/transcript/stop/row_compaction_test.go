package stop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_ACompactionTurnStopEndsTheCompactionNotTheTurn(
	t *testing.T,
) {
	for _, kind := range []string{model.HookTurnStop, model.HookTurnFailed} {
		t.Run(kind, func(
			t *testing.T,
		) {
			c := mapfix.LiveChatRows(t)
			c.Mapped(model.CanonicalEvent{Kind: model.HookCompactPre, TurnID: "compact-1"}, mapfix.HooksSource())

			rows, _ := c.Mapped(model.CanonicalEvent{Kind: kind, TurnID: "compact-1", Message: "x"}, mapfix.HooksSource())

			require.Equal(t, []ledger.Kind{ledger.KindMarker}, mapfix.Kinds(rows))
			assert.Equal(t, ledger.MarkerCompactionEnded, mapfix.BodyOf[ledger.Marker](t, rows[0]).Kind)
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

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookCompactPre}, s)
	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.Marker{Kind: ledger.MarkerCompactionStarted, Detail: "manual"}, mapfix.BodyOf[ledger.Marker](t, rows[0]))
	again, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookCompactPre}, s)
	assert.Empty(t, again)

	rows, _ = c.Mapped(model.CanonicalEvent{
		Kind:      model.HookCompactPost,
		Interrupt: &model.InterruptEvent{Detail: "auto"},
	}, mapfix.HooksSource())
	assert.Equal(t, ledger.Marker{Kind: ledger.MarkerCompactionEnded, Detail: "auto"}, mapfix.BodyOf[ledger.Marker](t, rows[0]))
	none, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookCompactPost}, mapfix.HooksSource())
	assert.Empty(t, none, "an end of nothing open repeats one recorded")
}

func TestMap_ACompactionSpendsOnlyThePromptThatAskedForIt(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Commit(
		mapfix.CrowbarPrompt(t, "asked", "/shrink", ledger.DeliveryRestart),
		mapfix.CrowbarPrompt(t, "typed", "also check the tests", ledger.DeliveryType),
		mapfix.CrowbarPrompt(t, "queued", "hello", ledger.DeliveryRestart),
	)
	s := mapfix.HooksSource()
	s.CompactCommand = "/shrink"

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookCompactPre}, s)

	require.Equal(t, []ledger.Kind{ledger.KindMarker, ledger.KindPromptSettled}, mapfix.Kinds(rows))
	assert.Equal(t, ledger.PromptSettled{RequestID: "asked", Consumed: true, Reason: ledger.ReasonProviderBuiltin},
		mapfix.BodyOf[ledger.PromptSettled](t, rows[1]))
}

func TestMap_ARunnerThatIsNotLiveOpensNoCompaction(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	s := mapfix.HooksSource()
	s.RunnerID = "run-0"

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookCompactPre}, s)

	assert.Empty(t, rows)
}
