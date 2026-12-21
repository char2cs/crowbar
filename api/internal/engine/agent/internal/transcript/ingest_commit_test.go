package transcript_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestIngestCommit_APromptOpensATurnAndTitlesTheChat(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)

	_, _, err := f.Dispatch(t, canonical.Event{Kind: canonical.HookUserPrompt, Message: "\n  fix the build\nplease"})

	require.NoError(t, err)
	turn, running := f.State(t).RunningTurn()
	require.True(t, running)
	assert.Equal(t, draftfix.TestRunner, turn.RunnerID)
	assert.Equal(t, []string{"fix the build"}, f.Titles.Titles, "a title the chat's words derive, best-effort")
}

func TestIngestCommit_ATitleThatCannotBeSetDoesNotFailTheHook(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Titles.Err = errors.New("titles are not kept here")

	_, _, err := f.Dispatch(t, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})

	require.NoError(t, err)
	assert.Equal(t, []string{"go"}, f.Titles.Titles)
}

func TestIngestCommit_AnEndOnAnEndingRunnerIsRecordedUnheld(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})
	f.Turns.Ending = true

	_, _, err := f.Dispatch(t, canonical.Event{Kind: canonical.HookTurnStop, Message: "done"})

	require.NoError(t, err)
	_, running := f.State(t).RunningTurn()
	assert.False(t, running)
}

func TestIngestCommit_APromptOfAnEndingRunnerOpensNoTurn(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Turns.Ending = true

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})

	_, running := f.State(t).RunningTurn()
	assert.False(t, running)
}

func TestIngestCommit_AnEventUnderATurnTheChatNeverHadOpensItOnlyWhereTheDescriptorSaysSo(
	t *testing.T,
) {
	for name, opens := range map[string]bool{"a descriptor that names it": true, "one that does not": false} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := ingestfix.NewIngestFixture(t)
			f.Agent.Opens["tool_pre"] = opens

			f.DispatchOn(t, model.ChannelHooks, withTurn(mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash"), "pt-9"))

			_, running := f.State(t).RunningTurn()
			assert.Equal(t, opens, running)
		})
	}
}

func withTurn(
	ev canonical.Event,
	turnID string,
) canonical.Event {
	ev.TurnID = turnID
	return ev
}

func TestIngestCommit_AStreamedDeltaIsPublishedAndForgottenWhenTheTurnEnds(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks,
		canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		mapfix.Delta(canonical.HookMessageDelta, "m1", "hel"),
	)
	require.Len(t, f.Frames.Deltas, 1)
	assert.Equal(t, "hel", f.Frames.Deltas[0].Text)
	assert.Len(t, f.Ingest.Snapshot(draftfix.TestChat, f.State(t)), 1)

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookTurnStop, TurnID: "pt-1"})

	assert.Empty(t, f.Ingest.Snapshot(draftfix.TestChat, f.State(t)))
	assert.Equal(t, []string{"hel"}, said(f.Rows()), "what streamed and was never completed is kept at the end")
}

func TestIngestPrepare_AnInjectedEchoSaysNothing(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Prefixes = ingestfix.InjectedPrefixes{Prefix: "handoff blob"}
	f.Build()

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "handoff blob"})

	assert.Equal(t, []modelledger.Kind{modelledger.KindRunnerStarted, modelledger.KindTurnStarted}, mapfix.Kinds(f.Rows()))
	assert.Empty(t, f.Titles.Titles)
}

func TestIngestPrepare_AnInjectedPrefixIsStrippedFromWhatIsLeft(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Prefixes = ingestfix.InjectedPrefixes{Prefix: "context: "}
	f.Build()

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "context: fix it"})

	message := mapfix.BodyOf[prompt.UserMessage](t, f.Rows()[1])
	assert.Equal(t, "fix it", message.Text)
	assert.Equal(t, ledger.OriginProvider, message.Origin)
}

func TestIngestPrepare_APromptTheHarnessInjectedIsHarnessNotUser(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Agent.Injected = func(
		text string,
	) bool {
		return strings.HasPrefix(text, "<harness>")
	}

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "<harness> note"})

	assert.Equal(t, ledger.OriginHarness, mapfix.BodyOf[prompt.UserMessage](t, f.Rows()[1]).Origin)
	assert.Empty(t, f.Titles.Titles, "only the user's words title a chat")
}

func TestIngestPrepare_APromptsAttachmentRefsAreRestoredWhenTheyCanBe(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		Refs ingestfix.FakeRefs
		want string
	}{
		"restored":         {ingestfix.FakeRefs{Suffix: " +ref"}, "go +ref"},
		"restore not able": {ingestfix.FakeRefs{Err: errors.New("no home")}, "go"},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := ingestfix.NewIngestFixture(t)
			f.Refs = tc.Refs
			f.Build()

			f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})

			assert.Equal(t, tc.want, mapfix.BodyOf[prompt.UserMessage](t, f.Rows()[1]).Text)
		})
	}
}

func raiseAsk(
	t *testing.T,
	f *ingestfix.IngestFixture,
	raw []byte,
	channel model.Channel,
) (
	ask string,
) {
	t.Helper()
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})
	_, ask, err := f.DispatchRaw(t, canonical.Event{
		Kind:   canonical.HookPermission,
		Choice: &choice.Prompt{Kind: "tool_permission", ToolName: "Bash", ToolInput: raw},
	}, raw, channel)
	require.NoError(t, err)
	return ask
}

func TestIngestPrepare_AHeldAskIsParkedOnTheDesk(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Agent.Capable = true
	f.Agent.Capability = answer.Capability{Keys: []string{"allow", "deny"}}

	ask := raiseAsk(t, f, []byte(`{}`), model.ChannelHooks)

	require.NotEmpty(t, ask)
	require.Len(t, f.Answers.Prompts, 1)
	held := f.Answers.Prompts[0]
	assert.Equal(t, ask, held.ChoiceID)
	assert.Equal(t, draftfix.TestRunner, held.RunnerID)
	assert.Equal(t, canonical.HookPermission, held.Event)
	assert.Equal(t, f.Agent.Capability, held.Keys)
}

func TestIngestPrepare_AnAskThatCannotBeAnsweredIsNeverParked(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		Capable bool
		Showing bool
	}{
		"a descriptor that cannot answer it": {false, false},
		"the native view is showing":         {true, true},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := ingestfix.NewIngestFixture(t)
			f.Agent.Capable = tc.Capable
			f.Surface.Showing = tc.Showing

			ask := raiseAsk(t, f, []byte(`{}`), model.ChannelHooks)

			assert.Empty(t, ask)
			assert.Empty(t, f.Answers.Prompts)
			require.Len(t, f.State(t).PendingAsks(), 1)
			assert.False(t, f.State(t).PendingAsks()[0].Answerable)
		})
	}
}

func TestIngestPrepare_AnOversizeAPIAskIsRecordedRefusedNotLeftPending(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Agent.Capable = true
	raw := []byte(`{"command":"` + strings.Repeat("x", port.MaxAnswerPayload) + `"}`)

	ask := raiseAsk(t, f, raw, model.ChannelAPI)

	assert.Empty(t, ask, "nothing holds it")
	assert.Empty(t, f.State(t).PendingAsks(), "no card waits on an answer its CLI was refused")
	rows := f.Rows()
	require.Equal(t, []modelledger.Kind{modelledger.KindAsk, modelledger.KindAskResolved}, mapfix.Kinds(rows[len(rows)-2:]))
	assert.Equal(t, ledger.ResolutionRefused, mapfix.BodyOf[session.AskResolved](t, rows[len(rows)-1]).Resolution)
	assert.True(t, mapfix.BodyOf[session.Ask](t, rows[len(rows)-2]).ToolInputTruncated, "its input is cut, not dropped")
}

func TestIngestPrepare_ATurnStopRecordsWhatWasStreamedOnlyWhenTheProviderEndsAtAnAction(
	t *testing.T,
) {
	for name, endsAtAction := range map[string]bool{"ending at an action": true, "not": false} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := ingestfix.NewIngestFixture(t)
			f.Agent.EndsAtAction = endsAtAction
			f.DispatchOn(t, model.ChannelHooks,
				canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1", Message: "go"},
				mapfix.Answer("a1", "before the call"),
				mapfix.ToolEvent(canonical.HookToolPre, "t1", "Bash"),
			)

			assert.Equal(t, endsAtAction, len(said(f.Rows())) == 1)
		})
	}
}

func TestIngestPrepare_ACompactionIsMarkedWithItsCommandOnTheTurnStop(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Agent.CompactText = " /compact "
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1", Message: "go"})

	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookCompactPre, TurnID: "pt-1"})

	rows := f.Rows()
	assert.Equal(t, session.MarkerCompactionStarted, mapfix.BodyOf[session.Marker](t, rows[len(rows)-1]).Kind)
}
