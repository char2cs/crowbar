package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

func usageLimitNotice() terminal.Notice {
	return terminal.Notice{Kind: terminal.NoticeUsageLimit, Text: "You've hit your usage limit", EndsTurn: true}
}

func TestTerminalNotice_ANoticeFailsTheTurnItsRunnerRuns(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks,
		canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"},
		withTurn(delta(hook.MessageDelta, "m1", "partly"), "pt-1"),
	)

	f.ingest.FailTurnOnNotice(t.Context(), f.runner, usageLimitNotice())

	rows := f.rows()
	require.Equal(t, []ledger.Kind{ledger.KindAssistantText, ledger.KindTurnFailed}, kinds(rows[len(rows)-2:]))
	assert.Equal(t, "partly", bodyOf[ledger.AssistantText](t, rows[len(rows)-2]).Text, "what it streamed is kept")
	failed := bodyOf[ledger.TurnFailed](t, rows[len(rows)-1])
	assert.Equal(t, terminal.NoticeUsageLimit, failed.Reason)
	assert.Equal(t, hook.FailureLimit, failed.Kind)
	exit, err := f.ingest.ExitRows(f.state(t), testChat, testRunner)
	require.NoError(t, err)
	assert.Empty(t, exit)
}

func TestTerminalNotice_ANoticeEndsNothingNotItsRunners(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "go"})
	before := len(f.rows())

	other := f.runner
	other.ID = "run-2"
	f.ingest.FailTurnOnNotice(t.Context(), other, usageLimitNotice())
	gone := f.runner
	gone.CurrentChatID = "chat-deleted"
	f.ingest.FailTurnOnNotice(t.Context(), gone, usageLimitNotice())

	assert.Len(t, f.rows(), before)
	_, running := f.state(t).RunningTurn()
	assert.True(t, running)
}

func TestTerminalNotice_ANoticeWithNothingRunningSettlesTheCarriedPrompts(
	t *testing.T,
) {
	f := newIngestFixture(t)
	_, _, err := f.ledger.Append(t.Context(), testChat, crowbarPrompt(t, "req-1", "hello", ledger.DeliveryRestart))
	require.NoError(t, err)

	f.ingest.FailTurnOnNotice(t.Context(), f.runner, usageLimitNotice())

	assert.Empty(t, f.state(t).PendingPrompts())
	assert.Contains(t, kinds(f.rows()), ledger.KindTurnFailed)
}

func TestTerminalNotice_ANoticeThatIsNoUsageLimitCarriesNoFailureKind(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "go"})

	f.ingest.FailTurnOnNotice(t.Context(), f.runner, terminal.Notice{Kind: "quota", Text: "out of room"})

	failed := bodyOf[ledger.TurnFailed](t, f.rows()[len(f.rows())-1])
	assert.Equal(t, "quota", failed.Reason)
	assert.Empty(t, failed.Kind)
}
