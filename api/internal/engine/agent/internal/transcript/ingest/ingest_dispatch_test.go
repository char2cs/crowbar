package ingest_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func said(
	rows []ledger.Row,
) (
	out []string,
) {
	var fold ledger.MessageFold
	for _, r := range rows {
		fold.Apply(r)
	}
	for _, message := range fold.Messages() {
		out = append(out, message.Text)
	}
	return out
}

func TestIngestDispatch_ASurfaceGatedEventFlowsOnlyOnItsSurface(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		Showing bool
		Frames  int
	}{
		"the native view is showing": {true, 0},
		"the chat is showing":        {false, 1},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := ingestfix.NewIngestFixture(t)
			f.Agent.Surfaces["message_delta"] = []string{model.SurfaceChat}
			f.Surface.Showing = tc.Showing
			f.DispatchOn(t, model.ChannelHooks,
				model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1", Message: "go"},
				mapfix.Delta(model.HookMessageDelta, "m1", "hel"),
			)

			assert.Len(t, f.Frames.Deltas, tc.Frames)
		})
	}
}

func TestIngestDispatch_AnEventWithNoDeclaredSurfacesIsNeverGated(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Surface.Showing = true

	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1", Message: "go"})

	_, running := f.State(t).RunningTurn()
	assert.True(t, running)
}

func TestIngestDispatch_AHookOfAChatGoneIsRefused(
	t *testing.T,
) {
	ev := model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "x"}
	for name, tc := range map[string]struct {
		chat           string
		StubbedPresent bool
		Err            error
		want           string
	}{
		"a runner of no chat":      {"", true, nil, "gone"},
		"a chat deleted":           {"chat-deleted", false, nil, "gone"},
		"a thread store that fail": {draftfix.TestChat, true, errors.New("disk"), "disk"},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := ingestfix.NewIngestFixture(t)
			f.Runner.CurrentChatID = tc.chat
			f.Threads = ingestfix.FakeThreads{StubbedPresent: map[string]bool{tc.chat: tc.StubbedPresent}, Err: tc.Err}
			f.Build()

			_, _, err := f.Dispatch(t, ev)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestIngestDispatch_AChatGoneIsNotFound(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Runner.CurrentChatID = ""

	_, _, err := f.Dispatch(t, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "x"})

	require.ErrorIs(t, err, problem.ErrNotFound)
}

func TestIngestDispatch_SessionEventsAreTheRunnersNotTheLedgers(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)

	_, _, err := f.Dispatch(t, model.CanonicalEvent{Kind: model.HookSessionStart, SessionID: "s-1"})
	require.NoError(t, err)
	_, _, err = f.Dispatch(t, model.CanonicalEvent{Kind: model.HookSessionEnd})
	require.NoError(t, err)

	require.Len(t, f.Turns.Started, 1)
	assert.Len(t, f.Rows(), 1)

	_, _, err = f.Dispatch(t, model.CanonicalEvent{Kind: model.HookTelemetry})
	require.ErrorIs(t, err, port.ErrHookNotRecorded)
}

func TestIngestDispatch_AnExitedRunnersLastWordsAreItsTurns(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "go"})
	exit, err := ledger.Exit(f.State(t), ledger.RunnerExited{RunnerID: draftfix.TestRunner, Reason: "exited"}, "exited")
	require.NoError(t, err)
	_, _, err = f.Ledger.Append(t.Context(), draftfix.TestChat, exit...)
	require.NoError(t, err)

	_, _, err = f.Dispatch(t, model.CanonicalEvent{Kind: model.HookTurnStop, Message: "the last word"})
	require.NoError(t, err)
	_, _, err = f.Dispatch(t, model.CanonicalEvent{Kind: model.HookSessionStart, SessionID: "s-late"})

	require.ErrorIs(t, err, port.ErrHookNotRecorded)
	assert.Empty(t, f.Turns.Started)
	assert.Equal(t, []string{"the last word"}, said(f.Rows()))
}

func TestIngestDispatch_AnEventTheLedgerNeverRecordsIsAcknowledgedAsNotRecorded(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)

	_, _, err := f.Dispatch(t, model.CanonicalEvent{Kind: "no_such_event"})

	require.ErrorIs(t, err, port.ErrHookNotRecorded)
	assert.Len(t, f.Rows(), 1)
}

func TestIngestDispatch_ACallWhosePayloadNamesNoDirectoryIsNamedFromTheThreadsCwd(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "go"})

	f.DispatchOn(t, model.ChannelHooks, ingestfix.ToolPre("edit", ingestfix.TestWorktree+"/src/a.go", ""))

	var targets []string
	for _, r := range f.Rows() {
		if r.Kind == ledger.KindToolCall {
			targets = append(targets, mapfix.BodyOf[ledger.ToolCall](t, r).Target)
		}
	}
	assert.Equal(t, []string{"src/a.go"}, targets)
}

func TestIngestDispatch_ACallIsLeftUnnamedWhenTheThreadHasNoCwd(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Dirs = ingestfix.FakeDirs{Err: errors.New("no cwd")}
	f.Build()
	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "go"})

	f.DispatchOn(t, model.ChannelHooks, ingestfix.ToolPre("edit", ingestfix.TestWorktree+"/src/a.go", ""))

	last := f.Rows()[len(f.Rows())-1]
	assert.Equal(t, ingestfix.TestWorktree+"/src/a.go", mapfix.BodyOf[ledger.ToolCall](t, last).Target)
}

func TestIngestDispatch_ATooLargeToolPayloadKeepsAShortCaptionAndAWholeBlob(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "go"})
	failed := mapfix.ToolEvent(model.HookToolFail, "t1", "Bash")
	failed.Tool.Error = strings.Repeat("é", 3000)

	f.DispatchOn(t, model.ChannelHooks, failed)

	call := mapfix.BodyOf[ledger.ToolCall](t, f.Rows()[len(f.Rows())-1])
	assert.LessOrEqual(t, len(call.Error), 2<<10)
	assert.NotEmpty(t, call.ResultRef)
	whole, err := f.Blobs.Get(call.ResultRef)
	require.NoError(t, err)
	assert.Equal(t, failed.Tool.Error, string(whole))
	assert.Equal(t, f.Naming.Opened, f.Naming.Released)
}

func TestTerminalMatch_AScreenIsMatchedAgainstItsProvidersDescriptor(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Screens = ingestfix.FakeScreens{
		Known:  true,
		Notice: model.TerminalNotice{Kind: model.TerminalNoticeUsageLimit, Needle: "limit hit"},
		Prompt: model.TerminalPrompt{Kind: "workspace_trust", Needle: "trust this folder"},
	}
	f.Build()

	notice, ok := f.Ingest.MatchTerminalNotice(t.Context(), ingestfix.TestProvider, "limit hit")
	require.True(t, ok)
	assert.Equal(t, model.TerminalNoticeUsageLimit, notice.Kind)
	_, ok = f.Ingest.MatchTerminalNotice(t.Context(), ingestfix.TestProvider, "something else")
	assert.False(t, ok)

	prompt, ok := f.Ingest.MatchTerminalPrompt(t.Context(), ingestfix.TestProvider, "trust this folder")
	require.True(t, ok)
	assert.Equal(t, "workspace_trust", prompt.Kind)
	_, ok = f.Ingest.MatchTerminalPrompt(t.Context(), ingestfix.TestProvider, "something else")
	assert.False(t, ok)
}

func TestTerminalMatch_AProviderNoDescriptorKnowsMatchesNothing(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Screens = ingestfix.FakeScreens{Known: false, Notice: model.TerminalNotice{Needle: "x"}, Prompt: model.TerminalPrompt{Needle: "x"}}
	f.Build()

	_, ok := f.Ingest.MatchTerminalNotice(t.Context(), "no-such-provider", "x")
	assert.False(t, ok)
	_, ok = f.Ingest.MatchTerminalPrompt(t.Context(), "no-such-provider", "x")
	assert.False(t, ok)
}

func usageLimitNotice() model.TerminalNotice {
	return model.TerminalNotice{Kind: model.TerminalNoticeUsageLimit, Text: "You've hit your usage limit", EndsTurn: true}
}

func TestTerminalNotice_ANoticeFailsTheTurnItsRunnerRuns(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks,
		model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		withTurn(mapfix.Delta(model.HookMessageDelta, "m1", "partly"), "pt-1"),
	)

	f.Ingest.FailTurnOnNotice(t.Context(), f.Runner, usageLimitNotice())

	rows := f.Rows()
	require.Equal(t, []ledger.Kind{ledger.KindAssistantText, ledger.KindTurnFailed}, mapfix.Kinds(rows[len(rows)-2:]))
	assert.Equal(t, "partly", mapfix.BodyOf[ledger.AssistantText](t, rows[len(rows)-2]).Text, "what it streamed is kept")
	failed := mapfix.BodyOf[ledger.TurnFailed](t, rows[len(rows)-1])
	assert.Equal(t, model.TerminalNoticeUsageLimit, failed.Reason)
	assert.Equal(t, model.FailureLimit, failed.Kind)
	exit, err := f.Ingest.ExitRows(f.State(t), draftfix.TestChat, draftfix.TestRunner)
	require.NoError(t, err)
	assert.Empty(t, exit)
}

func TestTerminalNotice_ANoticeEndsNothingNotItsRunners(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "go"})
	before := len(f.Rows())

	other := f.Runner
	other.ID = "run-2"
	f.Ingest.FailTurnOnNotice(t.Context(), other, usageLimitNotice())
	gone := f.Runner
	gone.CurrentChatID = "chat-deleted"
	f.Ingest.FailTurnOnNotice(t.Context(), gone, usageLimitNotice())

	assert.Len(t, f.Rows(), before)
	_, running := f.State(t).RunningTurn()
	assert.True(t, running)
}

func TestTerminalNotice_ANoticeWithNothingRunningSettlesTheCarriedPrompts(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	_, _, err := f.Ledger.Append(t.Context(), draftfix.TestChat, mapfix.CrowbarPrompt(t, "req-1", "hello", ledger.DeliveryRestart))
	require.NoError(t, err)

	f.Ingest.FailTurnOnNotice(t.Context(), f.Runner, usageLimitNotice())

	assert.Empty(t, f.State(t).PendingPrompts())
	assert.Contains(t, mapfix.Kinds(f.Rows()), ledger.KindTurnFailed)
}

func TestTerminalNotice_ANoticeThatIsNoUsageLimitCarriesNoFailureKind(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.DispatchOn(t, model.ChannelHooks, model.CanonicalEvent{Kind: model.HookUserPrompt, Message: "go"})

	f.Ingest.FailTurnOnNotice(t.Context(), f.Runner, model.TerminalNotice{Kind: "quota", Text: "out of room"})

	failed := mapfix.BodyOf[ledger.TurnFailed](t, f.Rows()[len(f.Rows())-1])
	assert.Equal(t, "quota", failed.Reason)
	assert.Empty(t, failed.Kind)
}
