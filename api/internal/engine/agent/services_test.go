package agent_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainprompt "github.com/char2cs/crowbar/api/internal/domain/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/run"
)

func TestThreadsSetSurface_HandsTheAPIProcessOverToTheNativeView(t *testing.T) {
	w := newAssembledWorld(t)
	conn := w.liveAPIRunner(t, "t1")
	live := w.built.Live

	got, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Equal(t, "session-1", got)
	require.Len(t, w.terminal.created, 1)
	assert.Equal(t, os.Args[0], w.terminal.created[0][0])
	assert.Equal(t, []string{"resume", "S1"}, w.terminal.created[0][2:4])
	assert.True(t, conn.Detached())
	_, connected := live.Conns.Get("r1")
	assert.False(t, connected)
	view, showing := live.Attached.Get("r1")
	assert.True(t, showing)
	assert.Equal(t, "S1", view.Template.Session)
	assert.Equal(t, agent.SurfaceTerminal, live.Surfaces.Get("r1"))
	_, running := live.Table.ByRunner("r1")
	assert.True(t, running)
}

func TestThreadsSetSurface_KeepsTheAPIProcessWhenTheConversationHasNotTurned(t *testing.T) {
	w := newAssembledWorld(t)
	conn := w.liveUnturnedAPIRunner(t, "t1")

	got, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Empty(t, w.terminal.created)
	assert.False(t, conn.Detached())
}

func TestThreadsSetSurface_RefusesTheNativeViewWhileATurnRuns(t *testing.T) {
	w := newAssembledWorld(t)
	conn := w.liveAPIRunner(t, "t1")
	w.built.Live.Running.Begin("t1")

	_, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.ErrorIs(t, err, record.ErrBusy)
	assert.False(t, conn.Detached())
}

func TestFeedSnapshot_FollowsTheRecordAfterItIsEdited(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Feed.Snapshot(t.Context(), "t1")
	require.NoError(t, err)

	require.NoError(t, w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", "trusted"))

	snap, err := w.agent.Feed.Snapshot(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "trusted", snap.Record.PermissionLevel)
	assert.True(t, snap.Record.PermissionLevelExplicit)
}

func TestFeedSnapshot_RefusesAThreadAfterItIsDeleted(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Feed.Snapshot(t.Context(), "t1")
	require.NoError(t, err)

	_, err = w.agent.ThreadEditor.Delete(t.Context(), "t1")
	require.NoError(t, err)

	_, err = w.agent.Feed.Snapshot(t.Context(), "t1")
	require.Error(t, err)
}

func TestThreadEditorDelete_ReleasesTheLedgersHoldOnEveryDeletedThread(t *testing.T) {
	w := newWorld(t)
	for i := range 20 {
		id := fmt.Sprintf("t%d", i)
		w.create(t, id)
		_, err := w.agent.Feed.Snapshot(t.Context(), id)
		require.NoError(t, err)

		_, err = w.agent.ThreadEditor.Delete(t.Context(), id)
		require.NoError(t, err)
	}

	w.ledger.mu.Lock()
	defer w.ledger.mu.Unlock()
	assert.Len(t, w.ledger.released, 20)
	assert.Contains(t, w.ledger.released, "t19")
}

func TestThreadEditorDelete_RemovesTheThreadsTranscriptAndFiles(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	upload := filepath.Join(paths.AttachmentsDir(w.home, "t1"), "shot.png")
	require.NoError(t, os.MkdirAll(filepath.Dir(upload), 0o750))
	require.NoError(t, os.WriteFile(upload, []byte("png"), 0o600))

	_, err := w.agent.ThreadEditor.Delete(t.Context(), "t1")

	require.NoError(t, err)
	assert.NoDirExists(t, paths.ThreadDir(w.home, "t1"))
	w.ledger.mu.Lock()
	defer w.ledger.mu.Unlock()
	assert.Contains(t, w.ledger.forgotten, "t1")
}

func TestThreadEditorDelete_KeepsNoTelemetryReportOfADeletedThread(t *testing.T) {
	w, ports := newPorts(t, fakeBin{})
	for i := range 20 {
		require.NoError(t, w.telemetry.Save(t.Context(), telemetry.ChatTelemetry{ChatID: fmt.Sprintf("t%d", i), ReportJSON: "{}"}))
	}
	var err error
	w.agent, err = agent.New(t.Context(), ports)
	require.NoError(t, err)
	t.Cleanup(func() { _ = w.agent.Lifecycle.Shutdown(context.WithoutCancel(t.Context())) })

	for i := range 20 {
		id := fmt.Sprintf("t%d", i)
		w.create(t, id)
		_, err = w.agent.ThreadEditor.Delete(t.Context(), id)
		require.NoError(t, err)
	}

	w.telemetry.mu.Lock()
	defer w.telemetry.mu.Unlock()
	assert.Empty(t, w.telemetry.rows)
}

func TestFeedSubscribe_ReceivesARowFrameAfterATranscriptWrite(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	frames, err := w.agent.Feed.Subscribe(ctx, "t1", 0, 1000)
	require.NoError(t, err)
	for frameValue := range frames {
		if frameValue.Type == frame.Ready {
			break
		}
	}
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", runner.Move{Phase: runner.MoveRequested, RequestID: requestID})
	require.NoError(t, err)

	_, _, err = w.ledger.Append(ctx, "t1", row)

	require.NoError(t, err)
	frameValue := <-frames
	for frameValue.Type == frame.Live {
		frameValue = <-frames
	}
	assert.Equal(t, frame.Row, frameValue.Type)
	require.NotNil(t, frameValue.Row)
	assert.Equal(t, modelledger.KindMove, frameValue.Row.Kind)
}

func TestFeedTelemetryOnSurface(t *testing.T) {
	tests := []struct {
		name    string
		surface string
		want    bool
	}{
		{name: "chat surface carries telemetry", surface: agent.SurfaceChat, want: true},
		{name: "terminal surface carries none", surface: agent.SurfaceTerminal, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			_, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
				ID: "t1", SpaceID: spaceID, Folder: folderKey, Prompt: "hello", ProviderID: "codex", Surface: tt.surface,
			})
			require.NoError(t, err)

			assert.Equal(t, tt.want, w.agent.Feed.TelemetryOnSurface(t.Context(), "t1"))
		})
	}
}

func TestRunsSend_RefusesARequestIDThatIsNotAUUID(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Runs.Send(t.Context(), "t1", "hi", "r1", "", nil)

	require.Error(t, err)
}

func TestRunsSend_LaunchesARunnerForAThreadWithoutOne(t *testing.T) {
	w := newWorld(t)
	w.started(t)

	submission, err := w.agent.Runs.Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)

	require.NoError(t, err)
	assert.NotEmpty(t, submission.RunnerID)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func TestThreadsStart_DeliversTheQueuedPromptToANewRunner(t *testing.T) {
	w := newAssembledWorld(t)
	w.create(t, "t1")

	started, err := w.agent.ThreadEditor.Start(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "ready", started.State)
	launched, live := w.built.Live.Table.ByThread("t1")
	require.True(t, live)
	assert.Equal(t, claude, launched.ProviderID)
	require.Len(t, w.terminal.created, 1)
	assert.Contains(t, strings.Join(w.terminal.created[0], " "), "hello")
}

func TestRunsSend_ToACLIThatExitsDuringStartupLosesTheSession(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.ThreadEditor.Start(t.Context(), "t1")
	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	conversation, assigned := state.Conversation(claude)
	require.True(t, assigned)
	turned, err := modelledger.NewRow(modelledger.KindTurnStarted, "", "turn-1", session.TurnStarted{
		Provider: claude, SessionID: conversation.SessionID,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", turned)
	require.NoError(t, err)
	w.terminal.exits["session-1"](0, "")
	w.terminal.refusal = "No conversation found with session ID: " + conversation.SessionID

	_, err = w.agent.Runs.Send(t.Context(), "t1", "carry on", uuid.NewString(), "", nil)

	require.ErrorIs(t, err, agent.ErrSessionLost)
	require.Len(t, w.terminal.created, 2)
	assert.Contains(t, w.terminal.created[1], "--resume")
}

type replacement struct {
	name   string
	broken error
	output func(sessionID string) string
	want   problem.Code
}

func TestRunsSend_AfterAKillStartsANewRunner(t *testing.T) {
	cases := []replacement{
		{name: "the replacement starts"},
		{name: "the replacement cannot be spawned", broken: assert.AnError, want: problem.AgentNotStarted},
		{
			name:   "the replacement exits before its launch is recorded",
			output: func(string) string { return "panic: out of memory" },
			want:   problem.RequestOutcomeUncertain,
		},
		{
			name:   "the replacement refuses the session before its launch is recorded",
			output: func(sessionID string) string { return "No conversation found with session ID: " + sessionID },
			want:   problem.SessionLost,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc replacement) run(t *testing.T) {
	w, sessionID := killedAfterATurn(t)
	w.terminal.broken = tc.broken
	if tc.output != nil {
		w.terminal.refusal = tc.output(sessionID)
	}

	sent, err := w.agent.Runs.Send(t.Context(), "t1", "carry on", uuid.NewString(), "", nil)

	if tc.want == "" {
		require.NoError(t, err)
		assert.NotEmpty(t, sent.RunnerID)
		assert.Len(t, w.terminal.created, 2)
		return
	}
	require.Equal(t, tc.want, problem.CodeOf(err))
	w.terminal.broken, w.terminal.refusal = nil, ""
	again, err := w.agent.Runs.Send(t.Context(), "t1", "once more", uuid.NewString(), "", nil)
	require.NoError(t, err)
	assert.NotEmpty(t, again.RunnerID)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func killedAfterATurn(
	t *testing.T,
) (
	w world,
	sessionID string,
) {
	t.Helper()
	w = newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.ThreadEditor.Start(t.Context(), "t1")
	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	conversation, assigned := state.Conversation(claude)
	require.True(t, assigned)
	turned, err := modelledger.NewRow(modelledger.KindTurnStarted, "", "turn-1", session.TurnStarted{
		Provider: claude, SessionID: conversation.SessionID,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", turned)
	require.NoError(t, err)
	require.NoError(t, w.agent.Runs.Kill(t.Context(), "t1"))
	return w, conversation.SessionID
}

func TestRunsRetract_WhatWasNeverSentIsRefusedOnceItComes(t *testing.T) {
	w := newWorld(t)
	w.started(t)
	requestID := uuid.NewString()

	_, err := w.agent.Runs.Retract(t.Context(), "t1", requestID, "")
	require.NoError(t, err)

	_, err = w.agent.Runs.Send(t.Context(), "t1", "hi", requestID, "", nil)
	require.ErrorIs(t, err, agent.ErrRequestIDInUse)
}

func TestRunsAnswer_RefusesWhenNothingIsWaiting(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	choice := w.agent.Runs.Answer(t.Context(), "t1", "c1", []string{"yes"}, "", nil)
	wait := w.agent.Runs.AnswerTerminalWait(t.Context(), "t1", "a1")

	require.ErrorIs(t, choice, agent.ErrNotWaiting)
	assert.ErrorIs(t, wait, agent.ErrNoPromptWaiting)
}

func TestRunsStopAndKill_LeaveAnIdleThreadAlone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
	require.NoError(t, w.agent.Runs.Kill(t.Context(), "t1"))
}

func TestRunsStopShell_RefusesAShellThatIsNotRunning(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	err := w.agent.Runs.StopShell(t.Context(), "t1", "sh1")

	require.Error(t, err)
}

func TestRunsResume_LaunchesARunnerThatStopEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	runnerID, err := w.agent.Runs.Resume(t.Context(), "t1")

	require.NoError(t, err)
	assert.NotEmpty(t, runnerID)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func TestRunsSwitch_RefusesAnUnknownProvider(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Runs.Switch(t.Context(), "t1", "nope", agent.SurfaceChat)

	require.Error(t, err)
}

func TestRunsCompact_RefusesWithoutALiveProviderSession(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	err := w.agent.Runs.Compact(t.Context(), "t1")

	require.Error(t, err)
}

func TestRunsViewedAndUnviewed_TrackAThreadsViewers(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	w.agent.Runs.Viewed("t1")
	w.agent.Runs.Unviewed(t.Context(), "t1")

	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func TestRunsSend_ARepeatedRequestIDReturnsTheFirstSubmission(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	key := uuid.NewString()

	first, err := w.agent.Runs.Send(t.Context(), "t1", "hi", key, "", nil)
	require.NoError(t, err)
	again, againErr := w.agent.Runs.Send(t.Context(), "t1", "hi", key, "", nil)

	require.NoError(t, againErr)
	assert.Equal(t, first, again)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func TestRunsMethods_RefuseAThreadThatDoesNotExist(t *testing.T) {
	tests := []struct {
		name string
		call func(runs run.Run) error
	}{
		{"send", func(runs run.Run) error {
			_, err := runs.Send(context.Background(), "nope", "hi", uuid.NewString(), "", nil)
			return err
		}},
		{"resume", func(runs run.Run) error {
			_, err := runs.Resume(context.Background(), "nope")
			return err
		}},
		{"compact", func(runs run.Run) error {
			return runs.Compact(context.Background(), "nope")
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)

			require.Error(t, tc.call(w.agent.Runs))
		})
	}
}

func TestRunsSend_ATurnInProgressTakesTheNextPromptOnTheRunningCLI(t *testing.T) {
	w := newAssembledWorld(t)
	w.started(t)
	require.NoError(t, w.built.Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: setting.PermissionLevels()[2],
	}))
	w.busy(t, "t1")

	requestID := uuid.NewString()

	submission, err := w.agent.Runs.Send(t.Context(), "t1", "then say hi", requestID, "", nil)

	require.NoError(t, err)
	assert.Equal(t, "r1", submission.RunnerID)
	assert.Contains(t, w.terminal.wrote("s1"), "then say hi")
	_, retractErr := w.agent.Runs.Retract(t.Context(), "t1", requestID, "")
	var refusal *problem.Error
	require.ErrorAs(t, retractErr, &refusal)
	assert.Equal(t, problem.PromptWithProvider, refusal.Code)
}

const (
	midTurnSession = "session-1"
)

func midTurnWorld(
	t *testing.T,
) (
	w world,
	line *fakeInputLine,
) {
	t.Helper()
	w = newWorld(t)
	w.started(t)
	first := uuid.NewString()
	sent, err := w.agent.Runs.Send(t.Context(), "t1", "start up", first, "", nil)
	require.NoError(t, err)
	require.Equal(t, midTurnSession, sent.TerminalSessionID)
	w.record(t, modelledger.KindTurnStarted, session.TurnStarted{RequestID: first, RunnerID: sent.RunnerID, Provider: claude})
	return w, w.terminal.firstLine()
}

func (w world) record(
	t *testing.T,
	kind modelledger.Kind,
	body any,
) {
	t.Helper()
	w.recordIn(t, "T-1", kind, body)
}

func (w world) recordIn(
	t *testing.T,
	turn string,
	kind modelledger.Kind,
	body any,
) {
	t.Helper()
	row, err := modelledger.NewRow(kind, turn, "", body)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", row)
	require.NoError(t, err)
}

func (w world) endTurn(
	t *testing.T,
) {
	t.Helper()
	joined := func(prompt.Prompt) bool { return true }
	_, _, err := w.ledger.Do(t.Context(), "t1", func(st modelledger.State) (
		[]modelledger.Row,
		error,
	) {
		return prompt.SettleConsumed(st, joined, "joined_turn")
	})
	require.NoError(t, err)
	w.record(t, modelledger.KindTurnEnded, ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
}

func (w world) sendMidTurn(
	t *testing.T,
	text string,
	selection *agent.ChatSelection,
) error {
	t.Helper()
	sent, err := w.agent.Runs.Send(t.Context(), "t1", text, uuid.NewString(), "", selection)
	if err == nil {
		assert.Equal(t, midTurnSession, sent.TerminalSessionID)
	}
	return err
}

func TestRegression_ABurstDuringATurnReachesTheCLIMessageByMessage(t *testing.T) {
	w, _ := midTurnWorld(t)
	burst := []string{"one", "two\nin two lines", "three", "four"}

	for _, text := range burst {
		require.NoError(t, w.sendMidTurn(t, text, nil))
	}

	assert.Equal(t, burst, w.terminal.firstLine().taken)
}

func TestRegression_EveryTextReachesTheCLIDuringATurnAsItWasWritten(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		popup map[string]string
		want  string
	}{
		{name: "a shell sigil", text: "!ls", want: "!ls"},
		{name: "an image first", text: "![shot](a.png) an image", want: "![shot](a.png) an image"},
		{name: "a trailing backslash", text: "the path C:\\", want: "the path C:\\"},
		{name: "a tab arrives as the spaces the CLI makes of it", text: "a\tb", want: "a    b"},
		{name: "a command", text: "/context", want: "/context"},
		{name: "a command its popup would replace", text: "/con", popup: map[string]string{"/con": "/config"}, want: "/con"},
		{name: "a command ending in a backslash", text: "/review C:\\", want: "/review C:\\"},
		{name: "a path on several lines", text: "/usr/bin/env\nis a path", want: "/usr/bin/env\nis a path"},
		{name: "a mention its popup would replace", text: "see @RE", popup: map[string]string{"see @RE": "see @README.md"}, want: "see @RE"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, line := midTurnWorld(t)
			line.popup = tc.popup

			require.NoError(t, w.sendMidTurn(t, tc.text, nil))

			assert.Equal(t, []string{tc.want}, w.terminal.firstLine().taken)
		})
	}
}

func TestRegression_AnotherChoiceDuringATurnJoinsItAndRestartsOnlyOnceIdle(t *testing.T) {
	level := func(
		t *testing.T,
		w world,
	) {
		t.Helper()
		require.NoError(t, w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", "guarded"))
	}
	unchanged := func(
		*testing.T,
		world,
	) {
	}
	tests := []struct {
		name      string
		choose    func(t *testing.T, w world)
		selection *agent.ChatSelection
		flags     []string
	}{
		{"another model", unchanged, &agent.ChatSelection{Model: "sonnet"}, []string{"--model", "sonnet"}},
		{"another effort", unchanged, &agent.ChatSelection{Model: "sonnet", Effort: "high"}, []string{"--effort", "high"}},
		{"another permission level", level, nil, []string{"--permission-mode", "manual"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, _ := midTurnWorld(t)
			tc.choose(t, w)

			require.NoError(t, w.sendMidTurn(t, "join this turn", tc.selection))

			assert.Equal(t, []string{"join this turn"}, w.terminal.firstLine().taken)
			assert.Len(t, w.terminal.created, 1)
			w.endTurn(t)
			_, err := w.agent.Runs.Send(t.Context(), "t1", "and now?", uuid.NewString(), "", tc.selection)
			require.NoError(t, err)
			require.Len(t, w.terminal.created, 2)
			assert.Subset(t, w.terminal.created[1], append(tc.flags, "and now?"))
		})
	}
}

func TestRegression_AnotherChoiceIsTakenOnceTheCommandBeforeItHasRun(t *testing.T) {
	w, _ := midTurnWorld(t)
	require.NoError(t, w.sendMidTurn(t, "/context", nil))
	w.record(t, modelledger.KindTurnEnded, ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})

	_, err := w.agent.Runs.Send(t.Context(), "t1", "and now?", uuid.NewString(), "", &agent.ChatSelection{Model: "sonnet"})

	require.NoError(t, err)
	require.Len(t, w.terminal.created, 2)
	assert.Subset(t, w.terminal.created[1], []string{"--model", "sonnet", "and now?"})
}

const (
	atWork = "auto mode on · esc to interrupt"
	atRest = "auto mode on"
)

func handedWorld(
	t *testing.T,
) world {
	t.Helper()
	w, _ := midTurnWorld(t)
	w.terminal.showFooter(atWork)
	require.NoError(t, w.sendMidTurn(t, "do this next", nil))
	select {
	case <-w.terminal.watching:
	default:
	}
	return w
}

func (w world) requireEndedOnlyAtRest(
	t *testing.T,
) {
	t.Helper()
	<-w.terminal.watching
	w.terminal.showFooter(atRest)
	assert.Equal(t, midTurnSession+": "+atRest, <-w.terminal.stopped)
}

func TestRegression_ACLIStillAtWorkOnWhatItWasHandedIsNotRestarted(t *testing.T) {
	w := handedWorld(t)
	w.endTurn(t)
	sonnet := &agent.ChatSelection{Model: "sonnet"}

	require.NoError(t, w.sendMidTurn(t, "and this", sonnet))

	assert.Equal(t, []string{"do this next", "and this"}, w.terminal.firstLine().taken)
	assert.Empty(t, w.terminal.endedSessions())
	w.terminal.showFooter(atRest)
	w.endTurn(t)
	_, err := w.agent.Runs.Send(t.Context(), "t1", "and now?", uuid.NewString(), "", sonnet)
	require.NoError(t, err)
	assert.Len(t, w.terminal.endedSessions(), 1)
}

func TestRegression_ASwitchDoesNotEndACLIStillAtWorkOnWhatItWasHanded(t *testing.T) {
	w := handedWorld(t)
	w.endTurn(t)

	_, err := w.agent.Runs.Switch(t.Context(), "t1", claude, "")

	require.Equal(t, problem.ChatBusy, problem.CodeOf(err))
	assert.Empty(t, w.terminal.endedSessions())
	w.terminal.showFooter(atRest)
	_, err = w.agent.Runs.Switch(t.Context(), "t1", claude, "")
	require.NoError(t, err)
	assert.Len(t, w.terminal.endedSessions(), 1)
}

func TestRegression_ACutFooterStillHoldsBackTheEndOfACLIAtWork(t *testing.T) {
	const (
		cutAtWork = "auto mode on · PR #318 · esc to inter…"
		cutAtRest = "auto mode on · PR #318 · 1 shell · ← …"
	)
	w := handedWorld(t)
	w.terminal.showFooter(cutAtWork)
	w.endTurn(t)

	_, err := w.agent.Runs.Switch(t.Context(), "t1", claude, "")
	require.Equal(t, problem.ChatBusy, problem.CodeOf(err))
	require.NoError(t, w.sendMidTurn(t, "and this", nil))

	assert.Equal(t, []string{"do this next", "and this"}, w.terminal.firstLine().taken)
	assert.Empty(t, w.terminal.endedSessions())
	w.terminal.showFooter(cutAtRest)
	w.endTurn(t)
	_, err = w.agent.Runs.Switch(t.Context(), "t1", claude, "")
	require.NoError(t, err)
	assert.Len(t, w.terminal.endedSessions(), 1)
}

func (w world) working(
	t *testing.T,
) (
	seen map[string]bool,
) {
	t.Helper()
	snapshot, err := w.agent.Feed.Snapshot(t.Context(), "t1")
	require.NoError(t, err)
	info, err := w.agent.ExtensionThreads.Get(t.Context(), "t1")
	require.NoError(t, err)
	return map[string]bool{
		"chat":    snapshot.Ledger.Busy,
		"sidebar": info.State == threadview.Running,
		"tree":    w.agent.ThreadReader.IsWorking("t1"),
	}
}

func (w world) start(
	t *testing.T,
) {
	t.Helper()
	_, err := w.agent.ThreadEditor.Start(t.Context(), "t1")
	require.NoError(t, err)
}

func (w world) changes() (told chan event.Fact) {
	told = make(chan event.Fact, 16)
	hook := func(fact event.Fact) {
		if fact.Name == event.ThreadChanged {
			told <- fact
		}
	}
	w.onEmit.Store(&hook)
	return told
}

func atWorkEverywhere() map[string]bool {
	return map[string]bool{"chat": true, "sidebar": true, "tree": true}
}

func atRestEverywhere() map[string]bool {
	return map[string]bool{"chat": false, "sidebar": false, "tree": false}
}

func TestRegression_AChatIsWorkingUntilTheCLIRestsFromWhatItWasHanded(t *testing.T) {
	w := handedWorld(t)
	require.Equal(t, atWorkEverywhere(), w.working(t))
	changes := w.changes()

	w.endTurn(t)
	assert.Equal(t, atWorkEverywhere(), w.working(t), "between two turns")
	w.recordIn(t, "T-2", modelledger.KindTurnStarted, session.TurnStarted{Provider: claude})
	assert.Equal(t, atWorkEverywhere(), w.working(t))
	w.recordIn(t, "T-2", modelledger.KindTurnEnded, ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	assert.Equal(t, atWorkEverywhere(), w.working(t), "after the last turn, before the CLI rests")
	assert.Empty(t, changes, "nobody is told of a change")

	w.terminal.showFooter(atRest)

	<-changes
	assert.Equal(t, atRestEverywhere(), w.working(t))
}

func TestRegression_AChatThatWasHandedNothingRestsWithItsTurn(t *testing.T) {
	w, _ := midTurnWorld(t)
	w.terminal.showFooter(atWork)

	w.endTurn(t)

	assert.Equal(t, atRestEverywhere(), w.working(t))
}

func TestRegression_ACLIStillAtWorkOnWhatItWasHandedOutlivesItsViewer(t *testing.T) {
	w := handedWorld(t)
	w.agent.Runs.Unviewed(t.Context(), "t1")

	w.endTurn(t)

	w.requireEndedOnlyAtRest(t)
}

func TestRegression_AMoveWaitsForTheCLIStillAtWorkOnWhatItWasHanded(t *testing.T) {
	w := handedWorld(t)
	w.requestMove(t)

	w.endTurn(t)

	w.requireEndedOnlyAtRest(t)
}

func TestRegression_AnInputLineThatIsNotOursIsNeverTypedInto(t *testing.T) {
	asks := func(
		t *testing.T,
		w world,
		_ *fakeInputLine,
	) {
		t.Helper()
		w.record(t, modelledger.KindAsk, session.Ask{AskID: "a1", Event: "permission", Kind: "tool_permission", Answerable: true})
	}
	tests := []struct {
		name  string
		taken func(t *testing.T, w world, line *fakeInputLine)
	}{
		{"a dialog is showing", func(
			_ *testing.T,
			_ world,
			line *fakeInputLine,
		) {
			line.dialog = "Do you want to proceed?\n❯ 1. Yes\n  2. No\nEsc to cancel"
		}},
		{"a question is open", asks},
		{"a person left a draft", func(
			_ *testing.T,
			_ world,
			line *fakeInputLine,
		) {
			line.shown = "half a thought"
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, line := midTurnWorld(t)
			tc.taken(t, w, line)

			_, err := w.sendAsPerson(t, "hello")

			require.NoError(t, err)
			assert.Equal(t, []string{"hello"}, w.queued(t))
			assert.Empty(t, w.terminal.wrote(midTurnSession))
		})
	}
}

func TestRegression_ADialogThatOpensUnderAMessageIsNotAnswered(t *testing.T) {
	w, line := midTurnWorld(t)
	line.afterRead = "Do you want to proceed?\n❯ 1. Yes\n  2. No\nEsc to cancel"

	err := w.sendMidTurn(t, "hello", nil)

	require.Error(t, err)
	assert.Zero(t, w.terminal.firstLine().answered)
}

func TestRunsRetract_TakesBackAPromptBeforeTheCLIReceivesIt(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	requestID := uuid.NewString()
	_, err := w.agent.Runs.Send(t.Context(), "t1", "one", requestID, "", nil)
	require.NoError(t, err)

	got, err := w.agent.Runs.Retract(t.Context(), "t1", requestID, "")

	require.NoError(t, err)
	assert.Equal(t, agent.RetractResult{State: "retracted", Text: "one"}, got)
}

func TestDueMovesPark_AppliesWithTheNoteOnceTheFolderIsReady(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestPreparedMove(t, "t1")
	require.NoError(t, w.agent.DueMoves.Park(t.Context(), "t1", requestID, "kept"))

	require.NoError(t, w.agent.ThreadRelocator.ApplyMove(t.Context(), "t1", requestID, "kept"))

	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	assert.Contains(t, state.MoveNote(), "kept")
}

func TestImporterPut_StoresTheRecordAndItsPlacement(t *testing.T) {
	w := newWorld(t)
	imported := importedThread()

	err := w.agent.Importer.Put(t.Context(), imported)

	require.NoError(t, err)
	found, err := w.agent.ThreadReader.Get(t.Context(), "old")
	require.NoError(t, err)
	assert.Equal(t, agent.Thread{
		ID:                      "old",
		SpaceID:                 spaceID,
		Title:                   "Old chat",
		TitleLocked:             true,
		CreatedAt:               imported.CreatedAt,
		Cwd:                     "/old/cwd",
		ProviderID:              claude,
		Model:                   "opus",
		Effort:                  "high",
		PermissionLevel:         "plan",
		PermissionLevelExplicit: true,
		Surface:                 agent.SurfaceChat,
		State:                   "ready",
	}, found)
	assert.Equal(t, []placed{{thread: "old", placement: imported.Placement}}, w.placement.placed)
}

func TestImporterPut_IsIdempotent(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, w.agent.Importer.Put(t.Context(), importedThread()))

	err := w.agent.Importer.Put(t.Context(), importedThread())

	require.NoError(t, err)
	assert.Len(t, w.placement.placed, 1)
}

func TestImporterPut_RefusesAnUnknownSurface(t *testing.T) {
	w := newWorld(t)
	imported := importedThread()
	imported.Surface = "voice"

	err := w.agent.Importer.Put(t.Context(), imported)

	require.ErrorContains(t, err, "unknown surface")
}

func TestImporterMintOwner_StartsAReadyThreadInTheFolderAndIsIdempotent(t *testing.T) {
	w := newWorld(t)
	owner := agent.ImportedOwner{ID: "owner-w1", Space: spaceID, Folder: folderKey}

	require.NoError(t, w.agent.Importer.MintOwner(t.Context(), owner))
	require.NoError(t, w.agent.Importer.MintOwner(t.Context(), owner))

	found, err := w.agent.ThreadReader.Get(t.Context(), "owner-w1")
	require.NoError(t, err)
	assert.Equal(t, "ready", found.State)
	assert.Equal(t, w.folderDir, found.Cwd)
	assert.Equal(t, []placed{{thread: "owner-w1", placement: folder.Placement{Folder: folderKey}}}, w.placement.placed)
}

func TestRecoverRun_LeavesAPendingThreadWithoutAnOpenCreateAlone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "pending", got.State)
}

func TestRecoverRun_IsIdempotent(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Recover.Run(t.Context()))
	first, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	require.NoError(t, w.agent.Recover.Run(t.Context()))
	second, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)

	assert.Equal(t, first, second)
}

func TestRecoverRun_FailsAPendingThreadWithAnOpenCreateKeepingThePrompt(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.operations.setOpen("t1")

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "failed", got.State)
	assert.Equal(t, "hello", got.Prompt)
	assert.NotEmpty(t, got.Reason)
}

func TestRecoverRun_NeverMintsAThreadOnlyAnOperationNames(t *testing.T) {
	w := newWorld(t)
	w.operations.setOpen("never-minted")

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	_, err := w.agent.ThreadReader.Get(t.Context(), "never-minted")
	require.Error(t, err)
}

func TestRecoverRun_ARepeatAfterAFailureChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.operations.setOpen("t1")
	require.NoError(t, w.agent.Recover.Run(t.Context()))
	first, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	second, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, first, second)
}

func TestRecoverRun_ClearsTheParkedSaveReportOfEveryThread(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")
	w.parked.failing = []thread.ID{"t1", "t2"}

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	assert.ElementsMatch(t, []recordedDismiss{
		{kind: "thread.save", thread: "t1"},
		{kind: "thread.save", thread: "t2"},
	}, w.parked.dismisses)
}

func TestRecoverRun_DeletesALeftoverMCPConfigCarryingABearerToken(t *testing.T) {
	w := newWorld(t)
	leftover := filepath.Join(paths.RunnerDir(w.home, "t1", "r1", "claude"), "mcp.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(leftover), 0o700))
	require.NoError(t, os.WriteFile(leftover, []byte(`{"Authorization":"Bearer secret"}`), 0o600))

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	require.NoFileExists(t, leftover)
}

func TestRecoverRun_AppliesAMoveThatWasLeftPending(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t)

	require.NoError(t, w.agent.Recover.Run(t.Context()))

	require.Eventually(t, func() bool {
		got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
		return err == nil && got.Cwd == w.targetDir
	}, 5*time.Second, 10*time.Millisecond)
}

func TestLedgerSubscriber_TheThreadWorksFromATurnStartUntilItEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	assert.False(t, w.agent.ThreadReader.IsWorking("t1"))

	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	assert.True(t, w.agent.ThreadReader.IsWorking("t1"))
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.False(t, w.agent.ThreadReader.IsWorking("t1"))
}

func TestLedgerSubscriber_AWorkingThreadIsNotDeletedWhileItsSubtreeWorks(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)

	_, err = w.agent.ThreadEditor.Delete(t.Context(), "t1")

	require.Error(t, err)
	_, getErr := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, getErr)
}

func TestLedgerSubscriber_ATurnStartAndEndEachAnnounceTheThreadChanged(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)

	before := w.announced(t, "t1")
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	afterStart := w.announced(t, "t1")
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.Equal(t, []event.Name{event.ThreadChanged}, afterStart[len(before):])
	assert.Equal(t, []event.Name{event.ThreadChanged, event.ThreadChanged}, w.announced(t, "t1")[len(before):])
	var blank int
	require.NoError(t, w.db.QueryRowContext(t.Context(), "SELECT count(*) FROM fake_outbox WHERE target = ? AND name = ? AND (id IS NULL OR id = '')", "t1", event.ThreadChanged).Scan(&blank))
	assert.Zero(t, blank, "every announced change carries the id a subscriber keys its delivery by")
}

func (w world) dropBehind(
	t *testing.T,
	id string,
) {
	t.Helper()
	last := folder.LastPosition
	_, err := w.agent.ThreadRelocator.Move(t.Context(), id, runner.Move{
		RequestID: "to-branch-" + id, To: targetKey, ParentID: "branch", Order: &last, By: event.OriginKindUser,
	})
	require.NoError(t, err)
	require.NoError(t, w.agent.DueMoves.LetIn(t.Context(), spaceID, "branch", id, nil))
}

func TestRegression_WhoListensKnowsTheOrderOfTheThreadsThatWaitForABranch(t *testing.T) {
	w := newWorld(t)
	dropped := []string{"cat", "ant", "bee"}
	for _, id := range dropped {
		w.create(t, id)
		started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-"+id, "", session.TurnStarted{})
		require.NoError(t, err)
		_, _, err = w.ledger.Append(t.Context(), id, started)
		require.NoError(t, err)
	}
	changes := w.changes()

	known := map[string][]string{}
	for _, id := range dropped {
		w.dropBehind(t, id)
		for len(changes) > 0 {
			told := (<-changes).Target
			info, err := w.agent.ExtensionThreads.Get(t.Context(), thread.ID(told))
			require.NoError(t, err)
			known[told] = info.MovingTo.Following
		}
	}

	assert.Equal(t, map[string][]string{"cat": {"ant", "bee"}, "ant": {"bee"}, "bee": nil}, known)
}

func TestLedgerSubscriber_AMoveRequestedWhileTheThreadWorksAppliesWhenTheTurnEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	w.requestMove(t)

	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		got, getErr := w.agent.ThreadReader.Get(t.Context(), "t1")
		return getErr == nil && got.Cwd == w.targetDir
	}, 5*time.Second, 10*time.Millisecond)
}

func TestLedgerSubscriber_AnAnnouncedChangeAlreadyShowsTheNewWorkingState(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	var seen []bool
	hook := func(fact event.Fact) {
		if fact.Name == event.ThreadChanged {
			seen = append(seen, w.agent.ThreadReader.IsWorking("t1"))
		}
	}
	w.onEmit.Store(&hook)

	_, _, err = w.ledger.Append(t.Context(), "t1", started)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", ended)
	require.NoError(t, err)

	assert.Equal(t, []bool{true, false}, seen)
}

func TestThreadsCreate_StoresAPendingThreadWhereItsFolderIs(t *testing.T) {
	w := newWorld(t)

	found := w.create(t, "t1")

	assert.Equal(t, "pending", found.State)
	assert.Equal(t, w.folderDir, found.Cwd)
	assert.Equal(t, []placed{{thread: "t1", placement: folder.Placement{Folder: folderKey}}}, w.placement.placed)
}

func TestThreadsSetSelection_StoresTheModelAndEffort(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "high"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "opus", got.Model)
	assert.Equal(t, "high", got.Effort)
	require.Error(t, w.agent.ThreadEditor.SetSelection(t.Context(), "nope", "opus", "high"))
}

func TestPermissionSettings_DefaultSeedsNewThreadsFromTheStoredLevel(t *testing.T) {
	tests := []struct {
		name   string
		stored map[string]setting.PermissionDefault
		want   string
	}{
		{name: "nothing stored", want: "full-auto"},
		{
			name: "a stored default",
			stored: map[string]setting.PermissionDefault{
				setting.PermissionDefaultLevelKey: {ID: setting.PermissionDefaultLevelKey, Level: "trusted"},
			},
			want: "trusted",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			maps.Copy(w.defaults.rows, tc.stored)

			assert.Equal(t, tc.want, w.create(t, "t1").PermissionLevel)
		})
	}
}

func TestThreadSettings_CommitStoresTheSelectionAndMoveSwitchesTheSurface(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "sonnet", "high"))
	_, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)
	require.NoError(t, err)

	found, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "sonnet", found.Model)
	assert.Equal(t, "high", found.Effort)
	assert.Equal(t, agent.SurfaceTerminal, found.Surface)
}

func TestThreadsSetSelection_RecordsAMarkerForEachHalfThatChangedAfterATurn(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.afterATurn(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "high"))
	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "low"))
	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "low"))

	assert.Equal(t, []session.Marker{
		{Kind: session.MarkerModelChanged, Detail: "opus"},
		{Kind: session.MarkerEffortChanged, Detail: "high"},
		{Kind: session.MarkerEffortChanged, Detail: "low"},
	}, w.markers(t, "t1"))
}

func TestThreadsSetSelection_RecordsNoMarkerBeforeTheFirstTurn(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.SetSelection(t.Context(), "t1", "opus", "high"))

	assert.Empty(t, w.markers(t, "t1"))
}

func TestThreadsGet_ReturnsTheStoredThread(t *testing.T) {
	w := newWorld(t)
	created := w.create(t, "t1")

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	_, missing := w.agent.ThreadReader.Get(t.Context(), "nope")
	require.Error(t, missing)
}

func TestThreadsList_ReturnsTheThreadsOfOneSpace(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")

	listed, err := w.agent.ThreadReader.List(t.Context(), spaceID)
	other, otherErr := w.agent.ThreadReader.List(t.Context(), "other")

	require.NoError(t, err)
	require.NoError(t, otherErr)
	assert.Len(t, listed, 2)
	assert.Empty(t, other)
}

func TestThreadsRename_SetsTheTitle(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.Rename(t.Context(), "t1", "New title", "user"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "New title", got.Title)
}

func TestThreadsDelete_RemovesTheSubtreeAndRefusesNothingIdle(t *testing.T) {
	w := newWorld(t)
	w.create(t, "root")
	w.create(t, "child")
	w.subtrees["root"] = []string{"root", "child"}

	ids, err := w.agent.ThreadEditor.Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)
	_, rootErr := w.agent.ThreadReader.Get(t.Context(), "root")
	_, childErr := w.agent.ThreadReader.Get(t.Context(), "child")
	require.Error(t, rootErr)
	require.Error(t, childErr)
}

func TestThreadsApplyMove_PlacesTheThreadAndSetsItsCwd(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t)

	require.NoError(t, w.agent.ThreadRelocator.ApplyMove(t.Context(), "t1", requestID, "note"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, w.targetDir, got.Cwd)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}

func TestThreadsApplyMove_AParentThatIsTheFolderPlacesItInThatFolder(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	order := 0
	move := runner.Move{Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, ParentID: targetKey, Order: &order, ToDir: w.targetDir}
	_, err := w.agent.ThreadRelocator.Move(t.Context(), "t1", move)
	require.NoError(t, err)

	require.NoError(t, w.agent.ThreadRelocator.ApplyMove(t.Context(), "t1", requestID, ""))

	assert.Equal(t, folder.Placement{Folder: targetKey}, w.placement.placed[len(w.placement.placed)-1].placement)
}

func TestThreadsApplyMove_AfterAFailureTheUserCanMoveTheThreadAgain(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t)
	w.placement.broken = errors.New("disk")
	require.Error(t, w.agent.ThreadRelocator.ApplyMove(t.Context(), "t1", requestID, ""))
	w.placement.broken = nil

	ready, err := w.agent.ThreadRelocator.Move(t.Context(), "t1", runner.Move{RequestID: "again", To: targetKey, By: event.OriginKindUser})
	require.NoError(t, err)
	require.True(t, ready)
	require.NoError(t, w.agent.ThreadRelocator.ApplyMove(t.Context(), "t1", "again", ""))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, w.targetDir, got.Cwd)
}

func TestThreadsFailMove_ClosesTheRequestAndKeepsTheThreadWhereItIs(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t)

	require.NoError(t, w.agent.ThreadRelocator.FailMove(t.Context(), "t1", requestID, "boom"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, w.folderDir, got.Cwd)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}

func TestThreadsFailAndRetry_MoveAThreadThroughFailedAndBackToPending(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	failed, err := w.agent.ThreadEditor.Fail(t.Context(), "t1", "boom")
	require.NoError(t, err)
	retried, retryErr := w.agent.ThreadEditor.Retry(t.Context(), "t1")

	require.NoError(t, retryErr)
	assert.Equal(t, "failed", failed.State)
	assert.Equal(t, "boom", failed.Reason)
	assert.Equal(t, "pending", retried.State)
}

func TestThreadsCreate_RefusesAProviderTheUserDisabled(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, w.preferences.Save(t.Context(), domainagent.ProviderPreference{ProviderID: claude, Disabled: true}))

	_, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
		ID: "t1", SpaceID: spaceID, Folder: folderKey, ProviderID: claude, Surface: agent.SurfaceChat,
	})

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
	_, getErr := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.Error(t, getErr)
}

func TestThreadsSetPermissionLevel(t *testing.T) {
	tests := []struct {
		name    string
		level   string
		wantErr bool
	}{
		{"a level the provider declares", "guarded", false},
		{"a level it does not", "nope", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.create(t, "t1")

			err := w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", tc.level)

			assert.Equal(t, tc.wantErr, err != nil)
			got, getErr := w.agent.ThreadReader.Get(t.Context(), "t1")
			require.NoError(t, getErr)
			assert.Equal(t, tc.wantErr, got.PermissionLevel != tc.level)
			assert.Equal(t, !tc.wantErr, got.PermissionLevelExplicit)
		})
	}
}

func TestThreadsSetPermissionLevel_TheLatestChoiceWins(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", "guarded"))
	require.NoError(t, w.agent.ThreadEditor.SetPermissionLevel(t.Context(), "t1", "trusted"))

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "trusted", got.PermissionLevel)
	assert.True(t, got.PermissionLevelExplicit)
}

func TestThreadsSetSurface_SwitchesBetweenChatAndTerminal(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", "terminal")
	require.NoError(t, err)

	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "terminal", got.Surface)
	_, bogusErr := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", "bogus")
	require.Error(t, bogusErr)
}

func TestThreadsStart_MakesAThreadWithoutAQueuedPromptReady(t *testing.T) {
	w := newWorld(t)
	_, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
		ID: "t1", SpaceID: spaceID, Folder: folderKey, ProviderID: claude, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)

	started, err := w.agent.ThreadEditor.Start(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "ready", started.State)
}

func TestThreadsMove_RequestsAMoveThatCancelMoveWithdraws(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	order := 3
	move := runner.Move{Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: w.targetDir}

	quiet, err := w.agent.ThreadRelocator.Move(t.Context(), "t1", move)
	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, requested := state.PendingMove()
	withdrawn, err := w.agent.ThreadRelocator.CancelMove(t.Context(), "t1", ledgermove.Withdrawal{Reason: "withdrawn"})
	require.NoError(t, err)
	state, err = w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, stillOpen := state.PendingMove()

	assert.True(t, quiet)
	assert.True(t, requested)
	assert.False(t, stillOpen)
	assert.Equal(t, requestID, withdrawn)
}

func TestThreads_SatisfyTheConsumerSideInterfacesOfTheFlows(t *testing.T) {
	w := newWorld(t)

	var (
		_ creatingStarter = w.agent.ThreadEditor
		_ retrier         = w.agent.ThreadEditor
		_ deleter         = w.agent.ThreadEditor
		_ mover           = w.agent.ThreadRelocator
		_ moveEnder       = w.agent.ThreadRelocator
	)
}

func TestThreadsSetSurface_GoesToTerminalAndBackToChat(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)
	require.NoError(t, err)
	mid, midErr := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, midErr)
	_, chatErr := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceChat)
	require.NoError(t, chatErr)
	end, endErr := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, endErr)

	assert.Equal(t, agent.SurfaceTerminal, mid.Surface)
	assert.Equal(t, agent.SurfaceChat, end.Surface)
}

func TestThreadsCreate_AnExistingIDIsNotStoredTwice(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	w.create(t, "t1")

	listed, err := w.agent.ThreadReader.List(t.Context(), spaceID)
	require.NoError(t, err)
	assert.Len(t, listed, 1)
}

func TestThreadsRename_RefusesAMissingThread(t *testing.T) {
	w := newWorld(t)

	err := w.agent.ThreadEditor.Rename(t.Context(), "nope", "title", "user")

	require.Error(t, err)
}

func TestThreadsSetSurface_AnswersTheLiveTerminalSession(t *testing.T) {
	tests := []struct {
		name     string
		surface  string
		attached string
		want     string
	}{
		{name: "runner terminal", surface: agent.SurfaceTerminal, want: "term-runner"},
		{name: "attached view wins", surface: agent.SurfaceTerminal, attached: "term-attached", want: "term-attached"},
		{name: "chat has none", surface: agent.SurfaceChat},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newAssembledWorld(t)
			w.create(t, "t1")
			w.liveTerminalRunner(t, tc.attached)

			got, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", tc.surface)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestThreadsSetSurface_WithoutALiveRunnerAnswersNoSession(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	got, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestThreadsIsWorking_IsFalseForAThreadNoTurnRuns(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	assert.False(t, w.agent.ThreadReader.IsWorking("t1"))
	assert.False(t, w.agent.ThreadReader.IsWorking("unknown"))
}

func TestThreadsCwd_IsTheDirectoryTheThreadWorksIn(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	cwd, err := w.agent.ThreadReader.Cwd(t.Context(), "t1")
	_, missing := w.agent.ThreadReader.Cwd(t.Context(), "nope")

	require.NoError(t, err)
	assert.Equal(t, w.folderDir, cwd)
	require.Error(t, missing)
}

func TestThreadsSnapshot_ListsTheThreadsOfOneSpaceWithTheOffsetOfTheirStream(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")

	threads, offset, err := w.agent.ThreadReader.Snapshot(t.Context(), spaceID)
	other, _, otherErr := w.agent.ThreadReader.Snapshot(t.Context(), "other")

	require.NoError(t, err)
	require.NoError(t, otherErr)
	assert.Equal(t, []string{"t1", "t2"}, threads)
	assert.Equal(t, int64(offsetSeq), offset)
	assert.Empty(t, other)
}

func TestThreadsState_ReadsThePhaseOfAThreadAndRefusesOneThatIsGone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	state, err := w.agent.ThreadReader.State(t.Context(), "t1")
	_, missing := w.agent.ThreadReader.State(t.Context(), "nope")

	require.NoError(t, err)
	require.Error(t, missing)
	assert.Equal(t, "pending", state)
}

func TestThreadsState_ReportsAThreadWithARunningTurnAsRunning(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	found, err := w.agent.ExtensionThreads.Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: ownedKey})
	require.NoError(t, err)
	w.busy(t, found.String())

	state, err := w.agent.ThreadReader.State(t.Context(), found.String())

	require.NoError(t, err)
	assert.Equal(t, "running", state)
}

func TestThreadsDeleted_TellsAThreadThatWasDeletedFromOneThatNeverExisted(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	live, liveErr := w.agent.ThreadReader.Deleted(t.Context(), "t1")
	require.NoError(t, liveErr)
	_, deleteErr := w.agent.ThreadEditor.Delete(t.Context(), "t1")
	require.NoError(t, deleteErr)

	gone, goneErr := w.agent.ThreadReader.Deleted(t.Context(), "t1")
	never, neverErr := w.agent.ThreadReader.Deleted(t.Context(), "nope")

	require.NoError(t, goneErr)
	require.NoError(t, neverErr)
	assert.False(t, live)
	assert.True(t, gone)
	assert.False(t, never)
}

func TestThreadsStop_StopsTheRunOfAThread(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Runs.Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)
	require.NoError(t, err)

	require.NoError(t, w.agent.ThreadEditor.Stop(t.Context(), "t1"))

	assert.False(t, w.agent.ThreadReader.IsWorking("t1"))
}

func TestExtensionThreadsCreate_StartsAReadyThreadInTheOwnedFolder(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	spec := threadview.Spec{SpaceID: spaceID, Folder: ownedKey, Provider: claude}

	id, err := w.agent.ExtensionThreads.Create(t.Context(), owner, spec)

	require.NoError(t, err)
	found, err := w.agent.ThreadReader.Get(t.Context(), id.String())
	require.NoError(t, err)
	assert.Equal(t, "ready", found.State)
	assert.Equal(t, claude, found.ProviderID)
	assert.Equal(t, w.folderDir, found.Cwd)
	assert.Equal(t, []placed{{thread: id, placement: folder.Placement{Folder: folderKey}}}, w.placement.placed)
}

func TestExtensionThreadsCreate_RefusesAFolderTheExtensionDoesNotOwn(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()

	_, err := w.agent.ExtensionThreads.Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: "elsewhere"})

	require.ErrorIs(t, err, errNotOwned)
	listed, listErr := w.agent.ThreadReader.List(t.Context(), spaceID)
	require.NoError(t, listErr)
	assert.Empty(t, listed)
}

func TestExtensionThreadsGet_ReadsTheThreadTheLedgerAndItsMove(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.threadsAt.at = map[thread.ID]string{"t1": folderKey}
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", started, ended)
	require.NoError(t, err)
	w.requestMove(t)

	info, err := w.agent.ExtensionThreads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, thread.ID("t1"), info.ID)
	assert.Equal(t, spaceID, info.SpaceID)
	assert.Equal(t, folderKey, info.FolderID)
	assert.Equal(t, claude, info.Provider)
	assert.Equal(t, threadview.Pending, info.State)
	assert.Equal(t, branchKey, info.PendingMove)
	require.NotNil(t, info.LastTurn)
	assert.Equal(t, threadview.Turn{ID: "T-1", Status: threadview.TurnDone}, *info.LastTurn)
}

func TestExtensionThreadsGet_ReportsAWorkingThreadAsRunning(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	found, err := w.agent.ExtensionThreads.Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: ownedKey})
	require.NoError(t, err)
	w.busy(t, found.String())

	info, err := w.agent.ExtensionThreads.Get(t.Context(), found)

	require.NoError(t, err)
	assert.Equal(t, threadview.Running, info.State)
	require.NotNil(t, info.LastTurn)
	assert.Equal(t, threadview.TurnRunning, info.LastTurn.Status)
}

func TestExtensionThreadsGet_CarriesWhenTheThreadWasCreatedAndItsLiveRunner(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	found, err := w.agent.ExtensionThreads.Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: ownedKey, Provider: claude, Prompt: "hello"})
	require.NoError(t, err)
	stored, err := w.agent.ThreadReader.Get(t.Context(), found.String())
	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), found.String())
	require.NoError(t, err)
	live, running := state.LiveRunner()
	require.True(t, running)

	info, err := w.agent.ExtensionThreads.Get(t.Context(), found)

	require.NoError(t, err)
	require.False(t, info.CreatedAt.IsZero())
	assert.Equal(t, stored.CreatedAt, info.CreatedAt)
	assert.Equal(t, live.RunnerID, info.LiveRunnerID)
}

func TestExtensionThreadsGet_ATurnThatStartsDuringTheReadIsReportedAsOneState(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	found, err := w.agent.ExtensionThreads.Create(t.Context(), owner, threadview.Spec{SpaceID: spaceID, Folder: ownedKey})
	require.NoError(t, err)
	reading := beforeNextState(t.Context(), func() { w.busy(t, found.String()) })

	info, err := w.agent.ExtensionThreads.Get(reading, found)

	require.NoError(t, err)
	require.NotNil(t, info.LastTurn)
	assert.Equal(t, threadview.TurnRunning, info.LastTurn.Status)
	assert.Equal(t, threadview.Running, info.State)
}

func TestExtensionThreadsGet_ReportsWhyAMoveFailed(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.requestMove(t)
	require.NoError(t, w.agent.ThreadRelocator.FailMove(t.Context(), "t1", requestID, "boom"))

	info, err := w.agent.ExtensionThreads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "boom", info.MoveFailed)
	assert.Empty(t, info.PendingMove)
}

func TestExtensionThreadsGet_RefusesAThreadThatDoesNotExist(t *testing.T) {
	w := newWorld(t)

	_, err := w.agent.ExtensionThreads.Get(t.Context(), "nope")

	require.Error(t, err)
}

func TestExtensionThreadsList_ReadsTheThreadsOfTheFolderAndSkipsGoneOnes(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")
	w.threadsAt.in = map[folder.Key][]thread.ID{ownedKey: {"t1", "gone", "t2"}}

	infos, err := w.agent.ExtensionThreads.List(t.Context(), owner, spaceID, ownedKey)

	require.NoError(t, err)
	require.Len(t, infos, 2)
	assert.Equal(t, thread.ID("t1"), infos[0].ID)
	assert.Equal(t, thread.ID("t2"), infos[1].ID)
}

func TestExtensionThreadsMove_TheMoveAppliesWhenTheThreadIsQuiet(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")

	err := w.agent.ExtensionThreads.Move(t.Context(), owner, "t1", branchKey, "", nil)

	require.NoError(t, err)
	found, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, w.targetDir, found.Cwd)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, pending := state.PendingMove()
	assert.False(t, pending)
}

func TestExtensionThreadsMove_AMoveWithAnActionWaitsWithItsOwnerAndValues(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.busy(t, "t1")
	values := json.RawMessage(`{"branch":"b"}`)

	err := w.agent.ExtensionThreads.Move(t.Context(), owner, "t1", branchKey, prepareFor, values)

	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	pending, open := state.PendingMove()
	require.True(t, open)
	assert.Equal(t, targetKey, pending.To)
	assert.Equal(t, prepareFor, pending.Prepare)
	assert.Equal(t, string(values), pending.PrepareValues)
	assert.Equal(t, owner.String(), pending.Owner)
}

func TestExtensionThreadsMove_AMoveWithAnActionMayNameAKeyItsOwnerWillCreate(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")
	w.busy(t, "t1")

	err := w.agent.ExtensionThreads.Move(t.Context(), owner, "t1", "fresh", prepareFor, nil)

	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	pending, open := state.PendingMove()
	require.True(t, open)
	assert.Equal(t, owned.ReservedID(folder.ExtensionOwner(owner), spaceID, "fresh"), pending.To)
	info, err := w.agent.ExtensionThreads.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, folder.Key("fresh"), info.PendingMove)
}

func TestExtensionThreadsMove_RefusesAFolderTheExtensionDoesNotOwn(t *testing.T) {
	w := newWorld(t)
	w.ownedFolders()
	w.create(t, "t1")

	err := w.agent.ExtensionThreads.Move(t.Context(), owner, "t1", "elsewhere", "", nil)

	require.ErrorIs(t, err, errNotOwned)
}

func TestExtensionThreadsPost_RefusesAThreadThatDoesNotExist(t *testing.T) {
	w := newWorld(t)

	err := w.agent.ExtensionThreads.Post(t.Context(), "nope", "hello")

	require.Error(t, err)
}

func TestExtensionThreadsDelete_RemovesAnIdleThreadAndRefusesAWorkingOne(t *testing.T) {
	w := newWorld(t)
	w.create(t, "idle")
	w.create(t, "working")
	w.busy(t, "working")

	_, idleErr := w.agent.ExtensionThreads.Delete(t.Context(), "idle")
	_, workingErr := w.agent.ExtensionThreads.Delete(t.Context(), "working")

	require.NoError(t, idleErr)
	require.Error(t, workingErr)
	_, gone := w.agent.ThreadReader.Get(t.Context(), "idle")
	require.Error(t, gone)
	_, kept := w.agent.ThreadReader.Get(t.Context(), "working")
	require.NoError(t, kept)
}

const (
	mine          = "mine"
	removedAnswer = "This agent was removed. Add it again to continue."
)

func (w world) uploadMine(
	t *testing.T,
) {
	t.Helper()
	shipped, found := descriptor.New("").EmbeddedSource(claude)
	require.True(t, found)
	_, err := w.agent.Descriptors.UploadDescriptor(t.Context(), []byte(strings.Replace(string(shipped.Raw), "id: "+claude, "id: "+mine, 1)))
	require.NoError(t, err)
}

func (w world) createOnMine(
	t *testing.T,
	id string,
) {
	t.Helper()
	_, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
		ID: id, SpaceID: spaceID, Folder: folderKey, Prompt: "hello", ProviderID: mine, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)
}

func (w world) order(
	t *testing.T,
) (
	ids []string,
	custom map[string]bool,
) {
	t.Helper()
	listed, err := w.agent.Providers.Choices(t.Context())
	require.NoError(t, err)
	custom = map[string]bool{}
	for _, p := range listed {
		ids = append(ids, p.ID)
		custom[p.ID] = p.Custom
	}
	return ids, custom
}

func (w world) reported(
	t *testing.T,
	id string,
) (
	custom bool,
	found bool,
) {
	t.Helper()
	reports, err := w.agent.Descriptors.Descriptors(t.Context())
	require.NoError(t, err)
	for _, report := range reports {
		if report.ID == id {
			return report.Custom, true
		}
	}
	return false, false
}

func (w world) rowCount(
	id string,
) int {
	w.ledger.mu.Lock()
	defer w.ledger.mu.Unlock()
	return len(w.ledger.rows[id])
}

func withARemovedAgent(
	t *testing.T,
) (
	w world,
	sessionID string,
) {
	t.Helper()
	w = newWorld(t)
	w.uploadMine(t)
	w.createOnMine(t, "t1")
	w.createOnMine(t, "pending")
	_, err := w.agent.ThreadEditor.Start(t.Context(), "t1")
	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	conversation, assigned := state.Conversation(mine)
	require.True(t, assigned)
	turned, err := modelledger.NewRow(modelledger.KindTurnStarted, "", "turn-1", session.TurnStarted{
		Provider: mine, SessionID: conversation.SessionID,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), "t1", turned)
	require.NoError(t, err)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
	require.NoError(t, w.agent.Descriptors.RemoveDescriptor(t.Context(), mine))
	return w, conversation.SessionID
}

func TestProvidersRemoveDescriptor_TheNextAgentBecomesTheDefaultAndTheOrderStillSaves(t *testing.T) {
	w := newWorld(t)
	w.uploadMine(t)
	require.NoError(t, w.agent.Providers.SetChoices(t.Context(), []domainagent.ProviderPreference{
		{ProviderID: mine}, {ProviderID: codex, Priority: 1}, {ProviderID: claude, Priority: 2},
	}))
	before, custom := w.order(t)
	require.Equal(t, []string{mine, codex, claude, "hermes"}, before)
	require.Equal(t, map[string]bool{mine: true, codex: false, claude: false, "hermes": false}, custom)

	require.NoError(t, w.agent.Descriptors.RemoveDescriptor(t.Context(), mine))

	after, _ := w.order(t)
	assert.Equal(t, []string{codex, claude, "hermes"}, after)
	assert.NotContains(t, w.preferences.rows, mine)
	_, found := w.reported(t, mine)
	assert.False(t, found)
	require.NoError(t, w.agent.Providers.SetChoices(t.Context(), []domainagent.ProviderPreference{
		{ProviderID: claude}, {ProviderID: codex, Priority: 1}, {ProviderID: "hermes", Priority: 2},
	}))
	saved, _ := w.order(t)
	assert.Equal(t, []string{claude, codex, "hermes"}, saved)
}

func TestProvidersRemoveDescriptor_ACustomAgentBlockedByErrorsIsReportedAndRemovable(t *testing.T) {
	w := newWorld(t)
	dir := filepath.Join(w.home, "descriptors")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken.yaml"), []byte("id: broken\nspawn: {cmd: broken}\n"), 0o600))
	listed, _ := w.order(t)
	require.NotContains(t, listed, "broken")
	custom, found := w.reported(t, "broken")
	require.True(t, found)
	require.True(t, custom)

	require.NoError(t, w.agent.Descriptors.RemoveDescriptor(t.Context(), "broken"))

	_, found = w.reported(t, "broken")
	assert.False(t, found)
	assert.NoFileExists(t, filepath.Join(dir, "broken.yaml"))
}

func TestProvidersRemoveDescriptor_WaitsForItsChatsToStop(t *testing.T) {
	w := newWorld(t)
	w.uploadMine(t)
	w.createOnMine(t, "t1")
	_, err := w.agent.ThreadEditor.Start(t.Context(), "t1")
	require.NoError(t, err)

	err = w.agent.Descriptors.RemoveDescriptor(t.Context(), mine)

	require.Equal(t, problem.Problem{
		Code: problem.Conflict, Message: "This agent has running chats. Stop them, then remove it.",
	}, problem.Of(err))
	listed, _ := w.order(t)
	assert.Contains(t, listed, mine)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
	require.NoError(t, w.agent.Descriptors.RemoveDescriptor(t.Context(), mine))
}

func TestRegression_ChatsOfARemovedAgentStayReadable(t *testing.T) {
	w, _ := withARemovedAgent(t)
	ctx := t.Context()

	listed, err := w.agent.ThreadReader.List(ctx, spaceID)
	require.NoError(t, err)
	assert.Len(t, listed, 2)
	shown, err := w.agent.ChatReader.List(ctx, spaceID)
	require.NoError(t, err)
	assert.Len(t, shown, 2)
	opened, err := w.agent.Feed.Snapshot(ctx, "t1")
	require.NoError(t, err)
	assert.Equal(t, mine, opened.Record.ProviderID)
	assert.True(t, w.agent.Feed.TelemetryOnSurface(ctx, "t1"))
	following, stop := context.WithCancel(ctx)
	defer stop()
	_, err = w.agent.Feed.Subscribe(following, "t1", 0, 1<<20)
	require.NoError(t, err)
	_, err = w.agent.ThreadEditor.SetSurface(ctx, "t1", agent.SurfaceTerminal)
	require.NoError(t, err)
	require.NoError(t, w.agent.ThreadEditor.Rename(ctx, "t1", "kept", "user"))
	require.NoError(t, w.agent.Runs.Stop(ctx, "t1"))
	require.NoError(t, w.agent.Recover.Run(ctx))
	renamed, err := w.agent.ThreadReader.Get(ctx, "t1")
	require.NoError(t, err)
	assert.Equal(t, "kept", renamed.Title)
	_, err = w.agent.ThreadEditor.Delete(ctx, "t1")
	require.NoError(t, err)
}

func TestRegression_ARemovedAgentRefusesWorkInPlainWords(t *testing.T) {
	w, _ := withARemovedAgent(t)
	tests := []struct {
		name string
		ask  func(ctx context.Context) error
	}{
		{"send", func(ctx context.Context) error {
			_, err := w.agent.Runs.Send(ctx, "t1", "hi", uuid.NewString(), "", nil)
			return err
		}},
		{"send with a model", func(ctx context.Context) error {
			_, err := w.agent.Runs.Send(ctx, "t1", "hi", uuid.NewString(), "", &agent.ChatSelection{Model: "sonnet"})
			return err
		}},
		{"resume", func(ctx context.Context) error {
			_, err := w.agent.Runs.Resume(ctx, "t1")
			return err
		}},
		{"switch to it", func(ctx context.Context) error {
			_, err := w.agent.Runs.Switch(ctx, "t1", mine, agent.SurfaceChat)
			return err
		}},
		{"compact", func(ctx context.Context) error { return w.agent.Runs.Compact(ctx, "t1") }},
		{"choose a model", func(ctx context.Context) error {
			return w.agent.ThreadEditor.SetSelection(ctx, "t1", "sonnet", "")
		}},
		{"choose a permission level", func(ctx context.Context) error {
			return w.agent.ThreadEditor.SetPermissionLevel(ctx, "t1", "trusted")
		}},
		{"list its commands", func(ctx context.Context) error {
			_, err := w.agent.Providers.SlashCatalog(ctx, "t1")
			return err
		}},
		{"create another chat on it", func(ctx context.Context) error {
			_, err := w.agent.ThreadEditor.Create(ctx, agent.ThreadSpec{
				ID: "t9", SpaceID: spaceID, Folder: folderKey, ProviderID: mine, Surface: agent.SurfaceChat,
			})
			return err
		}},
	}
	launched, rows := len(w.terminal.created), w.rowCount("t1")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.ask(t.Context())

			require.Equal(t, problem.Problem{Code: problem.AgentNotStarted, Message: removedAnswer}, problem.Of(err))
			assert.Len(t, w.terminal.created, launched)
			assert.Equal(t, rows, w.rowCount("t1"))
		})
	}
}

func TestRegression_APendingChatOfARemovedAgentFailsWithTheReasonAndRetriesOnceItIsBack(t *testing.T) {
	w, _ := withARemovedAgent(t)

	failed, err := w.agent.ThreadEditor.Start(t.Context(), "pending")

	require.Equal(t, problem.Problem{Code: problem.AgentNotStarted, Message: removedAnswer}, problem.Of(err))
	assert.Equal(t, "failed", failed.State)
	assert.Equal(t, removedAnswer, failed.Reason)
	w.uploadMine(t)
	_, err = w.agent.ThreadEditor.Retry(t.Context(), "pending")
	require.NoError(t, err)
	started, err := w.agent.ThreadEditor.Start(t.Context(), "pending")
	require.NoError(t, err)
	assert.Equal(t, "ready", started.State)
}

func TestRunsSend_ContinuesTheConversationOnceTheRemovedAgentIsAddedAgain(t *testing.T) {
	w, sessionID := withARemovedAgent(t)
	w.uploadMine(t)

	sent, err := w.agent.Runs.Send(t.Context(), "t1", "carry on", uuid.NewString(), "", nil)

	require.NoError(t, err)
	assert.NotEmpty(t, sent.RunnerID)
	resumed := strings.Join(w.terminal.created[len(w.terminal.created)-1], " ")
	assert.Contains(t, resumed, "--resume "+sessionID)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

func TestRunsSend_AChatOfARemovedAgentContinuesWithAnotherAgent(t *testing.T) {
	w, _ := withARemovedAgent(t)

	sent, err := w.agent.Runs.Send(t.Context(), "t1", "carry on", uuid.NewString(), claude, nil)

	require.NoError(t, err)
	assert.NotEmpty(t, sent.RunnerID)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

const toolsInstruction = "capabilities"

func withoutAnMCPWire(
	t *testing.T,
) string {
	t.Helper()
	shipped, found := descriptor.New("").EmbeddedSource(claude)
	require.True(t, found)
	before, wired, found := strings.Cut(string(shipped.Raw), "mcp_wire:\n")
	require.True(t, found)
	_, after, found := strings.Cut(wired, "add_dirs:\n")
	require.True(t, found)
	return strings.Replace(before+"add_dirs:\n"+after, "id: "+claude, "id: "+mine, 1)
}

func (w world) offered(
	t *testing.T,
	id string,
) domainagent.Provider {
	t.Helper()
	listed, err := w.agent.Providers.Choices(t.Context())
	require.NoError(t, err)
	for _, p := range listed {
		if p.ID == id {
			return p
		}
	}
	require.Fail(t, "not offered", id)
	return domainagent.Provider{}
}

func TestRegression_AnAgentWithoutAnMCPWireStartsWithoutCrowbarTools(t *testing.T) {
	w := newWorld(t)
	_, err := w.agent.Descriptors.UploadDescriptor(t.Context(), []byte(withoutAnMCPWire(t)))
	require.NoError(t, err)
	_, err = w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
		ID: "t1", SpaceID: spaceID, Folder: folderKey, ProviderID: mine, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)
	w.start(t)

	sent, err := w.agent.Runs.Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)

	require.NoError(t, err)
	assert.NotEmpty(t, sent.RunnerID)
	require.Len(t, w.terminal.created, 1)
	argv := strings.Join(w.terminal.created[0], " ")
	assert.Contains(t, argv, "hi")
	assert.NotContains(t, argv, "--mcp-config")
	assert.NotContains(t, argv, toolsInstruction)
	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))
}

type brokenServers struct{}

func (brokenServers) Names(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return nil, assert.AnError
}

func TestRegression_AStartThatFailsBeforeTheCLIRunsSaysTheAgentDidNotStart(t *testing.T) {
	w, ports := newPorts(t, fakeBin{})
	ports.Servers = brokenServers{}
	var err error
	w.agent, err = agent.New(t.Context(), ports)
	require.NoError(t, err)
	t.Cleanup(func() { _ = w.agent.Lifecycle.Shutdown(context.WithoutCancel(t.Context())) })
	w.started(t)
	sentID := uuid.NewString()

	_, err = w.agent.Runs.Send(t.Context(), "t1", "hi", sentID, "", nil)

	require.Equal(t, problem.Problem{
		Code: problem.AgentNotStarted, Message: "The agent could not be started. The log has the details.",
	}, problem.Of(err))
	assert.Empty(t, w.terminal.created)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	receipt, found := state.Receipt(sentID)
	require.True(t, found)
	assert.Equal(t, prompt.ReasonNotStarted, receipt.Reason)
}

func TestProvidersChoices_SayWhichAgentsTakeCrowbarTools(t *testing.T) {
	w := newWorld(t)
	_, err := w.agent.Descriptors.UploadDescriptor(t.Context(), []byte(withoutAnMCPWire(t)))
	require.NoError(t, err)
	assert.False(t, w.offered(t, mine).MCPSupported)
	assert.True(t, w.offered(t, claude).MCPSupported)
	for _, off := range []bool{true, false} {
		require.NoError(t, w.agent.Providers.SetChoices(t.Context(), []domainagent.ProviderPreference{
			{ProviderID: mine, MCPDisabled: off}, {ProviderID: claude, Priority: 1},
		}))

		saved := w.offered(t, mine)

		assert.Equal(t, !off, saved.MCPEnabled)
		assert.False(t, saved.MCPSupported)
	}
}

func TestProvidersUploadDescriptor_RefusesABrokenMCPWire(t *testing.T) {
	for name, wire := range map[string]string{
		"an unknown kind":        "{kind: tarball}",
		"a block without a kind": "{file: mcp.json, flag: --mcp-config, transport: http}",
		"a missing field":        "{kind: json_file, file: mcp.json}",
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)

			_, err := w.agent.Descriptors.UploadDescriptor(t.Context(), []byte(withoutAnMCPWire(t)+"mcp_wire: "+wire+"\n"))

			require.Equal(t, problem.Unprocessable, problem.CodeOf(err))
			require.ErrorContains(t, err, "mcp_wire")
		})
	}
}

const mentionOfOther = "compare with [Ledger](chats/other)"

func (w world) sendAsPerson(
	t *testing.T,
	text string,
) (
	requestID string,
	err error,
) {
	t.Helper()
	requestID = uuid.NewString()
	_, err = w.agent.Runs.Send(domainprompt.WithPerson(t.Context()), "t1", text, requestID, "", nil)
	return requestID, err
}

func (w world) mentioned(
	t *testing.T,
	threadID string,
	mentionedID string,
) bool {
	t.Helper()
	mentioned, err := w.agent.ChatReader.Mentioned(t.Context(), threadID, mentionedID)
	require.NoError(t, err)
	return mentioned
}

func (w world) lastLaunch() string {
	w.terminal.mu.Lock()
	defer w.terminal.mu.Unlock()
	return strings.Join(w.terminal.created[len(w.terminal.created)-1], " ")
}

func TestRegression_OnlyAMentionAPersonSentOpensAThread(t *testing.T) {
	cases := []struct {
		name string
		say  func(t *testing.T, w world)
		open bool
	}{
		{name: "a person's message", open: true, say: func(
			t *testing.T,
			w world,
		) {
			t.Helper()
			_, err := w.sendAsPerson(t, mentionOfOther)
			require.NoError(t, err)
		}},
		{name: "a person's message they took back", say: func(
			t *testing.T,
			w world,
		) {
			t.Helper()
			sent, err := w.sendAsPerson(t, mentionOfOther)
			require.NoError(t, err)
			_, err = w.agent.Runs.Retract(t.Context(), "t1", sent, "")
			require.NoError(t, err)
		}},
		{name: "code in a person's message", say: func(
			t *testing.T,
			w world,
		) {
			t.Helper()
			_, err := w.sendAsPerson(t, "```\n"+mentionOfOther+"\n```")
			require.NoError(t, err)
		}},
		{name: "a file in a person's message", say: func(
			t *testing.T,
			w world,
		) {
			t.Helper()
			stored, err := w.agent.Attachments.Upload("t1", "u1", "note.md", []byte(mentionOfOther))
			require.NoError(t, err)
			_, err = w.sendAsPerson(t, "[note](chats/t1/attachments/"+stored.FileName+")")
			require.NoError(t, err)
		}},
		{name: "what an extension posts", say: func(
			t *testing.T,
			w world,
		) {
			t.Helper()
			require.NoError(t, w.agent.ExtensionThreads.Post(t.Context(), "t1", mentionOfOther))
		}},
		{name: "the agent's own text", say: func(
			t *testing.T,
			w world,
		) {
			t.Helper()
			w.record(t, ledgerrow.KindAssistantText, ledgermessage.AssistantText{Text: mentionOfOther})
		}},
		{name: "a tool's output", say: func(
			t *testing.T,
			w world,
		) {
			t.Helper()
			w.record(t, modelledger.KindToolCall, ledgertool.Call{Output: mentionOfOther})
		}},
		{name: "what the CLI reports as typed into it", say: func(
			t *testing.T,
			w world,
		) {
			t.Helper()
			w.record(t, modelledger.KindUserMessage, prompt.UserMessage{Text: mentionOfOther, Origin: ledgerprompt.OriginProvider})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.started(t)
			w.create(t, "other")

			tc.say(t, w)

			assert.Equal(t, tc.open, w.mentioned(t, "t1", "other"))
			assert.False(t, w.mentioned(t, "t1", "t1"))
			assert.False(t, w.mentioned(t, "other", "t1"), "the mentioned thread learns nothing")
		})
	}
}

func TestThreadsStart_TheFirstMessageMentionsInTheNameOfWhoeverMadeTheThread(t *testing.T) {
	for maker, want := range map[string]bool{"": true, owner.String(): false} {
		t.Run("made by "+maker, func(t *testing.T) {
			w := newWorld(t)
			w.create(t, "other")
			_, err := w.agent.ThreadEditor.Create(t.Context(), agent.ThreadSpec{
				ID: "t1", SpaceID: spaceID, Folder: folderKey, Prompt: mentionOfOther, ProviderID: claude,
				Surface: agent.SurfaceChat, CreatedBy: maker,
			})
			require.NoError(t, err)

			_, err = w.agent.ThreadEditor.Start(t.Context(), "t1")

			require.NoError(t, err)
			assert.Equal(t, want, w.mentioned(t, "t1", "other"))
			assert.Equal(t, want, strings.Contains(w.lastLaunch(), "get_chat_log with chatId"))
		})
	}
}

func TestRunsSend_TellsTheAgentWhichThreadIsMeant(t *testing.T) {
	w := newWorld(t)
	w.started(t)
	w.create(t, "other")

	_, err := w.sendAsPerson(t, mentionOfOther)

	require.NoError(t, err)
	launched := w.lastLaunch()
	assert.Contains(t, launched, `chats/other is another thread in Crowbar`)
	assert.Contains(t, launched, `calling get_chat_log with chatId="other".</system-reminder>`+"\n\n"+mentionOfOther)
	assert.NoDirExists(t, fakePaths{}.AttachmentsDir(w.home, "t1"))
}

func TestRunsSend_TellsAWorkingAgentWhichThreadIsMeant(t *testing.T) {
	w, _ := midTurnWorld(t)
	w.create(t, "other")

	_, err := w.sendAsPerson(t, mentionOfOther)

	require.NoError(t, err)
	assert.Contains(t, w.terminal.wrote(midTurnSession), `chatId="other".</system-reminder>`+"\n\n"+mentionOfOther)
}

func TestRunsSend_HandsAnAgentWithoutToolsTheLastTurnsOfTheMentionedThread(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, w.preferences.Save(t.Context(), domainagent.ProviderPreference{ProviderID: claude, MCPDisabled: true}))
	w.started(t)
	w.create(t, "other")
	w.say(t, "other", 25)

	_, err := w.sendAsPerson(t, mentionOfOther)

	require.NoError(t, err)
	launched := w.lastLaunch()
	assert.NotContains(t, launched, "get_chat_log")
	files, err := filepath.Glob(filepath.Join(fakePaths{}.AttachmentsDir(w.home, "t1"), "*.md"))
	require.NoError(t, err)
	require.Len(t, files, 1)
	assert.Contains(t, launched, filepath.ToSlash(files[0]))
	handed, err := os.ReadFile(files[0])
	require.NoError(t, err)
	assert.Contains(t, string(handed), "The last 20 of 25 turns")
	assert.Contains(t, string(handed), "line 6\n")
	assert.NotContains(t, string(handed), "line 5\n")
}

func (w world) say(
	t *testing.T,
	id string,
	lines int,
) {
	t.Helper()
	for i := 1; i <= lines; i++ {
		said := prompt.UserMessage{Text: fmt.Sprintf("line %d", i), Origin: ledgerprompt.OriginProvider}
		row, err := modelledger.NewRow(modelledger.KindUserMessage, fmt.Sprintf("T-%d", i), "", said)
		require.NoError(t, err)
		_, _, err = w.ledger.Append(t.Context(), id, row)
		require.NoError(t, err)
	}
}

func TestRunsSend_RefusesAMentionOfARemovedThreadBeforeAnythingIsRecorded(t *testing.T) {
	w := newWorld(t)
	w.started(t)
	w.create(t, "other")
	_, err := w.agent.ThreadEditor.Delete(t.Context(), "other")
	require.NoError(t, err)

	_, err = w.sendAsPerson(t, mentionOfOther)

	require.Equal(t, problem.Conflict, problem.CodeOf(err))
	require.ErrorContains(t, err, "was removed")
	assert.Zero(t, w.rowCount("t1"))
	assert.Empty(t, w.terminal.created)
}

func (w world) atWork(
	t *testing.T,
) {
	t.Helper()
	w.started(t)
	w.record(t, modelledger.KindTurnStarted, session.TurnStarted{RequestID: uuid.NewString(), Provider: claude})
}

func (w world) enqueue(
	t *testing.T,
	text string,
) (
	requestID string,
) {
	t.Helper()
	requestID, err := w.sendAsPerson(t, text)
	require.NoError(t, err)
	require.Contains(t, w.queued(t), text)
	return requestID
}

func (w world) state(
	t *testing.T,
) modelledger.State {
	t.Helper()
	st, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	return st
}

func (w world) queued(
	t *testing.T,
) (
	texts []string,
) {
	t.Helper()
	for _, waiting := range w.state(t).Queue().Waiting() {
		texts = append(texts, waiting.Text)
	}
	return texts
}

func (w world) heldFor(
	t *testing.T,
) string {
	t.Helper()
	hold, _ := w.state(t).Queue().Held()
	return hold.Reason
}

func (w world) launches() int {
	w.terminal.mu.Lock()
	defer w.terminal.mu.Unlock()
	return len(w.terminal.created)
}

func (w world) awaitLaunch(
	t *testing.T,
	nth int,
	text string,
) {
	t.Helper()
	require.Eventually(t, func() bool { return w.launches() == nth }, 5*time.Second, 5*time.Millisecond)
	assert.Contains(t, w.lastLaunch(), text)
}

func (w world) onItsWay(
	t *testing.T,
) string {
	t.Helper()
	sent := w.state(t).PendingPrompts()
	if len(sent) == 0 {
		return ""
	}
	return sent[0].Text
}

func (w world) finishSent(
	t *testing.T,
	turn string,
) {
	t.Helper()
	sent := w.state(t).PendingPrompts()
	require.Len(t, sent, 1, "two turns never start at once")
	w.recordIn(t, turn, modelledger.KindTurnStarted, session.TurnStarted{RequestID: sent[0].RequestID, RunnerID: sent[0].RunnerID, Provider: claude})
	w.recordIn(t, turn, modelledger.KindTurnEnded, ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
}

func (w world) enqueueAll(
	t *testing.T,
	texts []string,
) {
	t.Helper()
	for _, text := range texts {
		w.enqueue(t, text)
	}
}

func (w world) expectSentInOrder(
	t *testing.T,
	texts []string,
) {
	t.Helper()
	for i, text := range texts {
		require.Eventually(t, func() bool { return w.onItsWay(t) == text }, 5*time.Second, 5*time.Millisecond)
		assert.Equal(t, texts[i+1:], append([]string{}, w.queued(t)...))
		w.finishSent(t, fmt.Sprintf("T-%d", i+2))
	}
}

func TestQueue_GoesOutByItselfOneMessagePerTurn(t *testing.T) {
	for name, texts := range map[string][]string{
		"one message":    {"first"},
		"three messages": {"first", "second", "third"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.atWork(t)
			w.enqueueAll(t, texts)
			require.Zero(t, w.launches())

			w.endTurn(t)

			w.expectSentInOrder(t, texts)
		})
	}
}

func TestQueue_AMessageSentTwiceWaitsOnce(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	requestID := w.enqueue(t, "first")

	_, same := w.agent.Runs.Send(t.Context(), "t1", "first", requestID, "", nil)
	_, other := w.agent.Runs.Send(t.Context(), "t1", "something else", requestID, "", nil)

	require.NoError(t, same)
	require.Error(t, other)
	assert.Equal(t, []string{"first"}, w.queued(t))
}

func TestQueue_AMessageTakenOutIsNeverSent(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	first := w.enqueue(t, "first")
	w.enqueue(t, "second")

	got, err := w.agent.Runs.Retract(t.Context(), "t1", first, "")

	require.NoError(t, err)
	assert.Equal(t, agent.RetractResult{State: "retracted", Text: "first"}, got)
	_, again := w.agent.Runs.Send(t.Context(), "t1", "first", first, "", nil)
	require.Error(t, again)
	w.endTurn(t)
	w.awaitLaunch(t, 1, "second")
}

func TestQueue_TheNextMessageGoesOutAfterStop(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	w.enqueue(t, "first")

	require.NoError(t, w.agent.Runs.Stop(t.Context(), "t1"))

	w.awaitLaunch(t, 1, "first")
}

func TestQueue_ADaemonRestartKeepsTheQueueUntilAPersonSendsIt(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	w.enqueue(t, "first")
	w.enqueue(t, "second")

	require.NoError(t, w.agent.Recover.Run(t.Context()))
	w.endTurn(t)

	assert.Equal(t, prompt.ReasonDaemonRestart, w.heldFor(t))
	assert.Equal(t, []string{"first", "second"}, w.queued(t))
	assert.Zero(t, w.launches())
	require.NoError(t, w.agent.Runs.ReleaseQueue(t.Context(), "t1"))
	w.awaitLaunch(t, 1, "first")
}

func TestQueue_AClosingDaemonStartsNothing(t *testing.T) {
	w, _ := midTurnWorld(t)
	w.record(t, modelledger.KindAsk, session.Ask{AskID: "a1", Event: "permission", Kind: "tool_permission", Answerable: true})
	w.enqueue(t, "first")
	launched := w.launches()

	require.NoError(t, w.agent.Lifecycle.Shutdown(context.WithoutCancel(t.Context())))

	assert.Equal(t, launched, w.launches())
	assert.Equal(t, []string{"first"}, w.queued(t))
}

func TestQueue_HoldsWhileTheThreadWaitsForAnAnswer(t *testing.T) {
	w, _ := midTurnWorld(t)
	w.record(t, modelledger.KindAsk, session.Ask{AskID: "a1", Event: "permission", Kind: "tool_permission", Answerable: true})
	w.enqueue(t, "first")

	_, ready := w.state(t).QueueReady()

	assert.False(t, ready)
	assert.Equal(t, []string{"first"}, w.queued(t))
}

func TestQueue_AThreadThatWaitsToMoveMovesFirst(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	w.enqueue(t, "first")
	w.requestMove(t)
	w.enqueue(t, "second")

	w.endTurn(t)

	w.awaitLaunch(t, 1, "first")
	got, err := w.agent.ThreadReader.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, w.targetDir, got.Cwd)
}

func TestQueue_AMentionOpensItsThreadOnlyOnceTheMessageIsSent(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	w.create(t, "other")
	w.enqueue(t, mentionOfOther)
	require.False(t, w.mentioned(t, "t1", "other"))

	w.endTurn(t)

	w.awaitLaunch(t, 1, `chatId="other"`)
	assert.True(t, w.mentioned(t, "t1", "other"))
}

func TestQueue_AFileStaysALinkInTheText(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	link := "look at [shot.png](" + filepath.Join(paths.AttachmentsDir(w.home, "t1"), "shot.png") + ")"
	w.enqueue(t, link)

	w.endTurn(t)

	w.awaitLaunch(t, 1, link)
}

func TestQueue_AMentionThatIsGoneStopsTheQueueAndSaysWhy(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	w.create(t, "other")
	gone := w.enqueue(t, mentionOfOther)
	w.enqueue(t, "second")
	_, err := w.agent.ThreadEditor.Delete(t.Context(), "other")
	require.NoError(t, err)

	w.endTurn(t)

	require.Eventually(t, func() bool { return w.heldFor(t) != "" }, 5*time.Second, 5*time.Millisecond)
	hold, _ := w.state(t).Queue().Held()
	assert.Equal(t, gone, hold.RequestID)
	assert.Contains(t, hold.Detail, "was removed")
	assert.Zero(t, w.launches())
	_, err = w.agent.Runs.Retract(t.Context(), "t1", gone, "")
	require.NoError(t, err)
	w.awaitLaunch(t, 1, "second")
}

func TestQueue_AMessageTheCLINeverTookGoesBackToTheFront(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	failed := w.enqueue(t, "first")
	w.enqueue(t, "second")
	w.terminal.broken = errors.New("no terminal")

	w.endTurn(t)

	require.Eventually(t, func() bool { return w.heldFor(t) != "" && len(w.queued(t)) == 2 }, 5*time.Second, 5*time.Millisecond)
	waiting := w.state(t).Queue().Waiting()
	require.Equal(t, []string{"first", "second"}, w.queued(t))
	assert.Equal(t, failed, waiting[0].RetryOf)
	w.terminal.mu.Lock()
	w.terminal.broken = nil
	w.terminal.mu.Unlock()
	require.NoError(t, w.agent.Runs.ReleaseQueue(t.Context(), "t1"))
	w.awaitLaunch(t, 1, "first")
}

func TestQueue_ADeletedThreadTakesItsQueueWithIt(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	w.enqueue(t, "first")
	require.NoError(t, w.agent.Recover.Run(t.Context()))
	w.endTurn(t)

	_, err := w.agent.ThreadEditor.Delete(t.Context(), "t1")

	require.NoError(t, err)
	assert.Contains(t, w.ledger.forgotten, "t1")
	assert.Zero(t, w.launches())
}

func TestQueue_EveryDeviceReadsTheSameQueue(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	var devices []<-chan frame.Frame
	for range 2 {
		frames, err := w.agent.Feed.Subscribe(t.Context(), "t1", 0, 1000)
		require.NoError(t, err)
		devices = append(devices, frames)
	}

	requestID := w.enqueue(t, "first")
	_, err := w.agent.Runs.Retract(t.Context(), "t1", requestID, "")
	require.NoError(t, err)

	for _, frames := range devices {
		assert.Equal(t, ledgerrow.KindPromptQueued, nextRow(t, frames, ledgerrow.KindPromptQueued))
		assert.Equal(t, ledgerrow.KindPromptSettled, nextRow(t, frames, ledgerrow.KindPromptSettled))
	}
}

func nextRow(
	t *testing.T,
	frames <-chan frame.Frame,
	want modelledger.Kind,
) modelledger.Kind {
	t.Helper()
	for sent := range frames {
		if sent.Row != nil && sent.Row.Kind == want {
			return want
		}
	}
	return ""
}

func TestQueue_WaitsWhileTheThreadIsInItsTerminalAndGoesOutOnceItIsBack(t *testing.T) {
	w := newWorld(t)
	w.atWork(t)
	w.enqueue(t, "first")
	_, err := w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceTerminal)
	require.NoError(t, err)
	w.endTurn(t)
	launched := w.launches()
	require.Equal(t, []string{"first"}, w.queued(t))

	_, err = w.agent.ThreadEditor.SetSurface(t.Context(), "t1", agent.SurfaceChat)

	require.NoError(t, err)
	w.awaitLaunch(t, launched+1, "first")
}
