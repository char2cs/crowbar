package transcript_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func (f *ingestFixture) dispatchRaw(
	t *testing.T,
	ev canonical.Event,
	raw []byte,
	channel session.Channel,
) (
	[]byte,
	string,
	error,
) {
	t.Helper()
	return f.ingest.Dispatch(t.Context(), f.runner, f.agent.bundle(), ev, raw, channel)
}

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

func toolPre(
	kind string,
	target string,
	cwd string,
) canonical.Event {
	return canonical.Event{
		Kind: hook.ToolPre,
		Tool: &tool.Event{Kind: kind, Target: target, Cwd: cwd},
	}
}

func TestIngestDispatch_ASurfaceGatedEventFlowsOnlyOnItsSurface(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		showing bool
		frames  int
	}{
		"the native view is showing": {true, 0},
		"the chat is showing":        {false, 1},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newIngestFixture(t)
			f.agent.surfaces["message_delta"] = []string{session.SurfaceChat}
			f.surface.showing = tc.showing
			f.dispatchOn(t, session.ChannelHooks,
				canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"},
				delta(hook.MessageDelta, "m1", "hel"),
			)

			assert.Len(t, f.frames.deltas, tc.frames)
		})
	}
}

func TestIngestDispatch_AnEventWithNoDeclaredSurfacesIsNeverGated(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.surface.showing = true

	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, TurnID: "pt-1", Message: "go"})

	_, running := f.state(t).RunningTurn()
	assert.True(t, running)
}

func TestIngestDispatch_AHookOfAChatGoneIsRefused(
	t *testing.T,
) {
	ev := canonical.Event{Kind: hook.UserPrompt, Message: "x"}
	for name, tc := range map[string]struct {
		chat    string
		present bool
		err     error
		want    string
	}{
		"a runner of no chat":      {"", true, nil, "gone"},
		"a chat deleted":           {"chat-deleted", false, nil, "gone"},
		"a thread store that fail": {testChat, true, errors.New("disk"), "disk"},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newIngestFixture(t)
			f.runner.CurrentChatID = tc.chat
			f.threads = fakeThreads{present: map[string]bool{tc.chat: tc.present}, err: tc.err}
			f.build()

			_, _, err := f.dispatch(t, ev)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestIngestDispatch_AChatGoneIsNotFound(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.runner.CurrentChatID = ""

	_, _, err := f.dispatch(t, canonical.Event{Kind: hook.UserPrompt, Message: "x"})

	require.ErrorIs(t, err, problem.ErrNotFound)
}

func TestIngestDispatch_SessionEventsAreTheRunnersNotTheLedgers(
	t *testing.T,
) {
	f := newIngestFixture(t)

	_, _, err := f.dispatch(t, canonical.Event{Kind: hook.SessionStart, SessionID: "s-1"})
	require.NoError(t, err)
	_, _, err = f.dispatch(t, canonical.Event{Kind: hook.SessionEnd})
	require.NoError(t, err)

	require.Len(t, f.turns.started, 1)
	assert.Len(t, f.rows(), 1)

	_, _, err = f.dispatch(t, canonical.Event{Kind: hook.Telemetry})
	require.ErrorIs(t, err, port.ErrHookNotRecorded)
}

func TestIngestDispatch_AnExitedRunnersLastWordsAreItsTurns(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "go"})
	exit, err := ledger.Exit(f.state(t), ledger.RunnerExited{RunnerID: testRunner, Reason: "exited"}, "exited")
	require.NoError(t, err)
	_, _, err = f.ledger.Append(t.Context(), testChat, exit...)
	require.NoError(t, err)

	_, _, err = f.dispatch(t, canonical.Event{Kind: hook.TurnStop, Message: "the last word"})
	require.NoError(t, err)
	_, _, err = f.dispatch(t, canonical.Event{Kind: hook.SessionStart, SessionID: "s-late"})

	require.ErrorIs(t, err, port.ErrHookNotRecorded)
	assert.Empty(t, f.turns.started)
	assert.Equal(t, []string{"the last word"}, said(f.rows()))
}

func TestIngestDispatch_AnEventTheLedgerNeverRecordsIsAcknowledgedAsNotRecorded(
	t *testing.T,
) {
	f := newIngestFixture(t)

	_, _, err := f.dispatch(t, canonical.Event{Kind: "no_such_event"})

	require.ErrorIs(t, err, port.ErrHookNotRecorded)
	assert.Len(t, f.rows(), 1)
}

func TestIngestDispatch_ACallWhosePayloadNamesNoDirectoryIsNamedFromTheThreadsCwd(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "go"})

	f.dispatchOn(t, session.ChannelHooks, toolPre("edit", testWorktree+"/src/a.go", ""))

	var targets []string
	for _, r := range f.rows() {
		if r.Kind == ledger.KindToolCall {
			targets = append(targets, bodyOf[ledger.ToolCall](t, r).Target)
		}
	}
	assert.Equal(t, []string{"src/a.go"}, targets)
}

func TestIngestDispatch_ACallIsLeftUnnamedWhenTheThreadHasNoCwd(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dirs = fakeDirs{err: errors.New("no cwd")}
	f.build()
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "go"})

	f.dispatchOn(t, session.ChannelHooks, toolPre("edit", testWorktree+"/src/a.go", ""))

	last := f.rows()[len(f.rows())-1]
	assert.Equal(t, testWorktree+"/src/a.go", bodyOf[ledger.ToolCall](t, last).Target)
}

func TestIngestDispatch_ATooLargeToolPayloadKeepsAShortCaptionAndAWholeBlob(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: "go"})
	failed := toolEvent(hook.ToolFail, "t1", "Bash")
	failed.Tool.Error = strings.Repeat("é", 3000)

	f.dispatchOn(t, session.ChannelHooks, failed)

	call := bodyOf[ledger.ToolCall](t, f.rows()[len(f.rows())-1])
	assert.LessOrEqual(t, len(call.Error), 2<<10)
	assert.NotEmpty(t, call.ResultRef)
	whole, err := f.blobs.Get(call.ResultRef)
	require.NoError(t, err)
	assert.Equal(t, failed.Tool.Error, string(whole))
	assert.Equal(t, f.naming.opened, f.naming.released)
}
