package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
)

func TestMap_ACompactionTurnStopEndsTheCompactionNotTheTurn(
	t *testing.T,
) {
	for _, kind := range []string{hook.TurnStop, hook.TurnFailed} {
		t.Run(kind, func(
			t *testing.T,
		) {
			c := liveChatRows(t)
			c.mapped(canonical.Event{Kind: hook.CompactPre, TurnID: "compact-1"}, hooksSource())

			rows, _ := c.mapped(canonical.Event{Kind: kind, TurnID: "compact-1", Message: "x"}, hooksSource())

			require.Equal(t, []ledger.Kind{ledger.KindMarker}, kinds(rows))
			assert.Equal(t, ledger.MarkerCompactionEnded, bodyOf[ledger.Marker](t, rows[0]).Kind)
		})
	}
}

func TestMap_ACompactionIsMarkedOnce(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")
	s := hooksSource()
	s.Manual = true

	rows, _ := c.mapped(canonical.Event{Kind: hook.CompactPre}, s)
	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.Marker{Kind: ledger.MarkerCompactionStarted, Detail: "manual"}, bodyOf[ledger.Marker](t, rows[0]))
	again, _ := c.mapped(canonical.Event{Kind: hook.CompactPre}, s)
	assert.Empty(t, again)

	rows, _ = c.mapped(canonical.Event{
		Kind:      hook.CompactPost,
		Interrupt: &canonical.InterruptEvent{Detail: "auto"},
	}, hooksSource())
	assert.Equal(t, ledger.Marker{Kind: ledger.MarkerCompactionEnded, Detail: "auto"}, bodyOf[ledger.Marker](t, rows[0]))
	none, _ := c.mapped(canonical.Event{Kind: hook.CompactPost}, hooksSource())
	assert.Empty(t, none, "an end of nothing open repeats one recorded")
}

func TestMap_ACompactionSpendsOnlyThePromptThatAskedForIt(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.commit(
		crowbarPrompt(t, "asked", "/shrink", ledger.DeliveryRestart),
		crowbarPrompt(t, "typed", "also check the tests", ledger.DeliveryType),
		crowbarPrompt(t, "queued", "hello", ledger.DeliveryRestart),
	)
	s := hooksSource()
	s.CompactCommand = "/shrink"

	rows, _ := c.mapped(canonical.Event{Kind: hook.CompactPre}, s)

	require.Equal(t, []ledger.Kind{ledger.KindMarker, ledger.KindPromptSettled}, kinds(rows))
	assert.Equal(t, ledger.PromptSettled{RequestID: "asked", Consumed: true, Reason: ledger.ReasonProviderBuiltin},
		bodyOf[ledger.PromptSettled](t, rows[1]))
}

func TestMap_ARunnerThatIsNotLiveOpensNoCompaction(
	t *testing.T,
) {
	c := liveChatRows(t)
	s := hooksSource()
	s.RunnerID = "run-0"

	rows, _ := c.mapped(canonical.Event{Kind: hook.CompactPre}, s)

	assert.Empty(t, rows)
}
