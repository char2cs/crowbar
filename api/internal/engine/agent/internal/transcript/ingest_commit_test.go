package transcript_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestIngestCommit_APromptOpensATurnAndTitlesTheChat(
	t *testing.T,
) {
	f := newIngestFixture(t)

	_, _, err := f.dispatch(t, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "\n  fix the build\nplease"})

	require.NoError(t, err)
	turn, running := f.state(t).RunningTurn()
	require.True(t, running)
	assert.Equal(t, testRunner, turn.RunnerID)
	assert.Equal(t, []string{"fix the build"}, f.titles.titles, "a title the chat's words derive, best-effort")
}

func TestIngestCommit_ATitleThatCannotBeSetDoesNotFailTheHook(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.titles.err = errors.New("titles are not kept here")

	_, _, err := f.dispatch(t, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "go"})

	require.NoError(t, err)
	assert.Equal(t, []string{"go"}, f.titles.titles)
}

func TestIngestCommit_AnEndOnAnEndingRunnerIsRecordedUnheld(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "go"})
	f.turns.ending = true

	_, _, err := f.dispatch(t, model.CanonicalEvent{Kind: model.HookTurnStop, Message: "done"})

	require.NoError(t, err)
	_, running := f.state(t).RunningTurn()
	assert.False(t, running)
}

func TestIngestCommit_APromptOfAnEndingRunnerOpensNoTurn(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.turns.ending = true

	f.dispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "go"})

	_, running := f.state(t).RunningTurn()
	assert.False(t, running)
}

func TestIngestCommit_AnEventUnderATurnTheChatNeverHadOpensItOnlyWhereTheDescriptorSaysSo(
	t *testing.T,
) {
	for name, opens := range map[string]bool{"a descriptor that names it": true, "one that does not": false} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newIngestFixture(t)
			f.agent.opens["tool_pre"] = opens

			f.dispatchOn(t, model.ChannelHooks, withTurn(toolEvent(model.HookToolPre, "t1", "Bash"), "pt-9"))

			_, running := f.state(t).RunningTurn()
			assert.Equal(t, opens, running)
		})
	}
}

func withTurn(
	ev model.CanonicalEvent,
	turnID string,
) model.CanonicalEvent {
	ev.TurnID = turnID
	return ev
}

func TestIngestCommit_AStreamedDeltaIsPublishedAndForgottenWhenTheTurnEnds(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, model.ChannelHooks,
		model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		delta(model.HookMessageDelta, "m1", "hel"),
	)
	require.Len(t, f.frames.deltas, 1)
	assert.Equal(t, "hel", f.frames.deltas[0].Text)
	assert.Len(t, f.ingest.Snapshot(testChat, f.state(t)), 1)

	f.dispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookTurnStop, TurnID: "pt-1"})

	assert.Empty(t, f.ingest.Snapshot(testChat, f.state(t)))
	assert.Equal(t, []string{"hel"}, said(f.rows()), "what streamed and was never completed is kept at the end")
}
