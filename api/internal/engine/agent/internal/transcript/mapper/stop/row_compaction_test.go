package stop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestMap_ACompactionTurnStopEndsTheCompactionNotTheTurn(
	t *testing.T,
) {
	for _, kind := range []string{canonical.HookTurnStop, canonical.HookTurnFailed} {
		t.Run(kind, func(
			t *testing.T,
		) {
			c := LiveChatRows(t)
			c.Mapped(canonical.Event{Kind: canonical.HookCompactPre, TurnID: "compact-1"}, HooksSource())

			rows, _ := c.Mapped(canonical.Event{Kind: kind, TurnID: "compact-1", Message: "x"}, HooksSource())

			require.Equal(t, []modelledger.Kind{modelledger.KindMarker}, Kinds(rows))
			assert.Equal(t, ledgermarker.CompactionEnded, BodyOf[session.Marker](t, rows[0]).Kind)
		})
	}
}

func TestMap_ACompactionIsMarkedOnce(
	t *testing.T,
) {
	c := LiveChatRows(t)
	turnID := c.Typed("go")
	s := HooksSource()
	s.Manual = true

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPre}, s)
	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, session.Marker{Kind: session.MarkerCompactionStarted, Detail: "manual"}, BodyOf[session.Marker](t, rows[0]))
	again, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPre}, s)
	assert.Empty(t, again)

	rows, _ = c.Mapped(canonical.Event{
		Kind:      canonical.HookCompactPost,
		Interrupt: &canonical.InterruptEvent{Detail: "auto"},
	}, HooksSource())
	assert.Equal(t, session.Marker{Kind: ledgermarker.CompactionEnded, Detail: "auto"}, BodyOf[session.Marker](t, rows[0]))
	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPost}, HooksSource())
	assert.Empty(t, none, "an end of nothing open repeats one recorded")
}

func TestMap_ACompactionSpendsOnlyThePromptThatAskedForIt(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Commit(
		CrowbarPrompt(t, "asked", "/shrink", prompt.DeliveryRestart),
		CrowbarPrompt(t, "typed", "also check the tests", prompt.DeliveryType),
		CrowbarPrompt(t, "queued", "hello", prompt.DeliveryRestart),
	)
	s := HooksSource()
	s.CompactCommand = "/shrink"

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPre}, s)

	require.Equal(t, []modelledger.Kind{modelledger.KindMarker, ledgerrow.KindPromptSettled}, Kinds(rows))
	assert.Equal(t, ledgerprompt.Settled{RequestID: "asked", Consumed: true, Reason: prompt.ReasonProviderBuiltin},
		BodyOf[ledgerprompt.Settled](t, rows[1]))
}

func TestMap_ARunnerThatIsNotLiveOpensNoCompaction(
	t *testing.T,
) {
	c := LiveChatRows(t)
	s := HooksSource()
	s.RunnerID = "run-0"

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookCompactPre}, s)

	assert.Empty(t, rows)
}
