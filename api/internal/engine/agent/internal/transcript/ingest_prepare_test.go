package transcript_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modelanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestIngestPrepare_AnInjectedEchoSaysNothing(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.prefixes = injectedPrefixes{prefix: "handoff blob"}
	f.build()

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "handoff blob"})

	assert.Equal(t, []ledger.Kind{ledger.KindRunnerStarted, ledger.KindTurnStarted}, kinds(f.rows()))
	assert.Empty(t, f.titles.titles)
}

func TestIngestPrepare_AnInjectedPrefixIsStrippedFromWhatIsLeft(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.prefixes = injectedPrefixes{prefix: "context: "}
	f.build()

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "context: fix it"})

	message := bodyOf[ledger.UserMessage](t, f.rows()[1])
	assert.Equal(t, "fix it", message.Text)
	assert.Equal(t, ledger.OriginProvider, message.Origin)
}

func TestIngestPrepare_APromptTheHarnessInjectedIsHarnessNotUser(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.agent.injected = func(
		text string,
	) bool {
		return strings.HasPrefix(text, "<harness>")
	}

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "<harness> note"})

	assert.Equal(t, ledger.OriginHarness, bodyOf[ledger.UserMessage](t, f.rows()[1]).Origin)
	assert.Empty(t, f.titles.titles, "only the user's words title a chat")
}

func TestIngestPrepare_APromptsAttachmentRefsAreRestoredWhenTheyCanBe(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		refs fakeRefs
		want string
	}{
		"restored":         {fakeRefs{suffix: " +ref"}, "go +ref"},
		"restore not able": {fakeRefs{err: errors.New("no home")}, "go"},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newIngestFixture(t)
			f.refs = tc.refs
			f.build()

			f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "go"})

			assert.Equal(t, tc.want, bodyOf[ledger.UserMessage](t, f.rows()[1]).Text)
		})
	}
}

func raiseAsk(
	t *testing.T,
	f *ingestFixture,
	raw []byte,
	channel session.Channel,
) (
	ask string,
) {
	t.Helper()
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "go"})
	_, ask, err := f.dispatchRaw(t, canonical.Event{
		Kind:   hook.Permission,
		Choice: &choice.Prompt{Kind: "tool_permission", ToolName: "Bash", ToolInput: raw},
	}, raw, channel)
	require.NoError(t, err)
	return ask
}

func TestIngestPrepare_AHeldAskIsParkedOnTheDesk(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.agent.capable = true
	f.agent.capability = modelanswer.Capability{Keys: []string{"allow", "deny"}}

	ask := raiseAsk(t, f, []byte(`{}`), session.ChannelHooks)

	require.NotEmpty(t, ask)
	require.Len(t, f.answers.prompts, 1)
	held := f.answers.prompts[0]
	assert.Equal(t, ask, held.ChoiceID)
	assert.Equal(t, testRunner, held.RunnerID)
	assert.Equal(t, hook.Permission, held.Event)
	assert.Equal(t, f.agent.capability, held.Keys)
}

func TestIngestPrepare_AnAskThatCannotBeAnsweredIsNeverParked(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		capable bool
		showing bool
	}{
		"a descriptor that cannot answer it": {false, false},
		"the native view is showing":         {true, true},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newIngestFixture(t)
			f.agent.capable = tc.capable
			f.surface.showing = tc.showing

			ask := raiseAsk(t, f, []byte(`{}`), session.ChannelHooks)

			assert.Empty(t, ask)
			assert.Empty(t, f.answers.prompts)
			require.Len(t, f.state(t).PendingAsks(), 1)
			assert.False(t, f.state(t).PendingAsks()[0].Answerable)
		})
	}
}

func TestIngestPrepare_AnOversizeAPIAskIsRecordedRefusedNotLeftPending(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.agent.capable = true
	raw := []byte(`{"command":"` + strings.Repeat("x", port.MaxAnswerPayload) + `"}`)

	ask := raiseAsk(t, f, raw, session.ChannelAPI)

	assert.Empty(t, ask, "nothing holds it")
	assert.Empty(t, f.state(t).PendingAsks(), "no card waits on an answer its CLI was refused")
	rows := f.rows()
	require.Equal(t, []ledger.Kind{ledger.KindAsk, ledger.KindAskResolved}, kinds(rows[len(rows)-2:]))
	assert.Equal(t, ledger.ResolutionRefused, bodyOf[ledger.AskResolved](t, rows[len(rows)-1]).Resolution)
	assert.True(t, bodyOf[ledger.Ask](t, rows[len(rows)-2]).ToolInputTruncated, "its input is cut, not dropped")
}

func TestIngestPrepare_ATurnStopRecordsWhatWasStreamedOnlyWhenTheProviderEndsAtAnAction(
	t *testing.T,
) {
	for name, endsAtAction := range map[string]bool{"ending at an action": true, "not": false} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newIngestFixture(t)
			f.agent.endsAtAction = endsAtAction
			f.dispatchOn(t, session.ChannelHooks,
				canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"},
				answer("a1", "before the call"),
				toolEvent(hook.ToolPre, "t1", "Bash"),
			)

			assert.Equal(t, endsAtAction, len(said(f.rows())) == 1)
		})
	}
}

func TestIngestPrepare_ACompactionIsMarkedWithItsCommandOnTheTurnStop(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.agent.compactText = " /compact "
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"})

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.CompactPre, TurnID: "pt-1"})

	rows := f.rows()
	assert.Equal(t, ledger.MarkerCompactionStarted, bodyOf[ledger.Marker](t, rows[len(rows)-1]).Kind)
}
