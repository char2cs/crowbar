package agent_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestRunsSend_RefusesARequestIDThatIsNotAUUID(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Runs().Send(t.Context(), "t1", "hi", "r1", "", nil)

	require.Error(t, err)
}

func TestRunsSend_LaunchesARunnerForAThreadWithoutOne(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	submission, err := w.agent.Runs().Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)

	require.NoError(t, err)
	assert.NotEmpty(t, submission.RunnerID)
	require.NoError(t, w.agent.Runs().Stop(t.Context(), "t1"))
}

func TestRunsRetract_RefusesAPromptThatWasNeverSent(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Runs().Retract(t.Context(), "t1", "r1")

	require.Error(t, err)
}

func TestRunsAnswer_RefusesWhenNothingIsWaiting(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	choice := w.agent.Runs().Answer(t.Context(), "t1", "c1", []string{"yes"}, "", nil)
	wait := w.agent.Runs().AnswerTerminalWait(t.Context(), "t1", "a1")

	require.ErrorIs(t, choice, agent.ErrNotWaiting)
	assert.ErrorIs(t, wait, agent.ErrNoPromptWaiting)
}

func TestRunsStopAndKill_LeaveAnIdleThreadAlone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Runs().Stop(t.Context(), "t1"))
	require.NoError(t, w.agent.Runs().Kill(t.Context(), "t1"))
}

func TestRunsStopShell_RefusesAShellThatIsNotRunning(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	err := w.agent.Runs().StopShell(t.Context(), "t1", "sh1")

	require.Error(t, err)
}

func TestRunsResume_LaunchesARunnerThatStopEnds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	runnerID, err := w.agent.Runs().Resume(t.Context(), "t1")

	require.NoError(t, err)
	assert.NotEmpty(t, runnerID)
	require.NoError(t, w.agent.Runs().Stop(t.Context(), "t1"))
}

func TestRunsSwitch_RefusesAnUnknownProvider(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Runs().Switch(t.Context(), "t1", "nope", agent.SurfaceChat)

	require.Error(t, err)
}

func TestRunsCompact_RefusesWithoutALiveProviderSession(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	err := w.agent.Runs().Compact(t.Context(), "t1")

	require.Error(t, err)
}

func TestRunsViewedAndUnviewed_TrackAThreadsViewers(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	w.agent.Runs().Viewed("t1")
	w.agent.Runs().Unviewed(t.Context(), "t1")

	require.NoError(t, w.agent.Runs().Stop(t.Context(), "t1"))
}

func TestRunsSend_ARepeatedRequestIDReturnsTheFirstSubmission(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	key := uuid.NewString()

	first, err := w.agent.Runs().Send(t.Context(), "t1", "hi", key, "", nil)
	require.NoError(t, err)
	again, againErr := w.agent.Runs().Send(t.Context(), "t1", "hi", key, "", nil)

	require.NoError(t, againErr)
	assert.Equal(t, first, again)
	require.NoError(t, w.agent.Runs().Stop(t.Context(), "t1"))
}

func TestRunsMethods_RefuseAThreadThatDoesNotExist(t *testing.T) {
	tests := []struct {
		name string
		call func(runs *agent.Runs) error
	}{
		{"send", func(runs *agent.Runs) error {
			_, err := runs.Send(context.Background(), "nope", "hi", uuid.NewString(), "", nil)
			return err
		}},
		{"resume", func(runs *agent.Runs) error {
			_, err := runs.Resume(context.Background(), "nope")
			return err
		}},
		{"compact", func(runs *agent.Runs) error {
			return runs.Compact(context.Background(), "nope")
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)

			require.Error(t, tc.call(w.agent.Runs()))
		})
	}
}

func TestRunsSend_ATurnInProgressTakesTheNextPromptOnTheRunningCLI(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	require.NoError(t, agent.StagesOf(w.agent).Live.Table.Add(model.Runner{
		ID: "r1", ProviderID: claude, TerminalSession: "s1", CurrentChatID: "t1",
		LaunchPermissionLevel: domain.PermissionLevels()[2],
	}))
	w.busy(t, "t1")

	requestID := uuid.NewString()

	submission, err := w.agent.Runs().Send(t.Context(), "t1", "then say hi", requestID, "", nil)

	require.NoError(t, err)
	assert.Equal(t, "r1", submission.RunnerID)
	assert.Contains(t, w.terminal.wrote("s1"), "then say hi")
	_, retractErr := w.agent.Runs().Retract(t.Context(), "t1", requestID)
	var refusal *problem.Error
	require.ErrorAs(t, retractErr, &refusal)
	assert.Equal(t, problem.PromptWithProvider, refusal.Code)
}

func TestRunsRetract_TakesBackAPromptBeforeTheCLIReceivesIt(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	requestID := uuid.NewString()
	_, err := w.agent.Runs().Send(t.Context(), "t1", "one", requestID, "", nil)
	require.NoError(t, err)

	got, err := w.agent.Runs().Retract(t.Context(), "t1", requestID)

	require.NoError(t, err)
	assert.Equal(t, agent.RetractResult{State: "retracted", Text: "one"}, got)
}

func TestRunsSend_AnInheritedLevelLaunchesUnderTheCurrentDefaultAndAnExplicitPickKeepsItself(t *testing.T) {
	tests := []struct {
		name     string
		explicit string
		want     string
	}{
		{name: "inherited", want: "full-auto"},
		{name: "explicit", explicit: "trusted", want: "trusted"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			stages := agent.StagesOf(w.agent)
			require.NoError(t, stages.Defaults.Set(t.Context(), "guarded"))
			w.create(t, "t1")
			if tt.explicit != "" {
				require.NoError(t, w.agent.Threads().SetPermissionLevel(t.Context(), "t1", tt.explicit))
			}
			require.NoError(t, stages.Defaults.Set(t.Context(), "full-auto"))

			_, err := w.agent.Runs().Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)

			require.NoError(t, err)
			runner, found := stages.Live.Table.ByThread("t1")
			require.True(t, found)
			assert.Equal(t, tt.want, runner.LaunchPermissionLevel)
			require.NoError(t, w.agent.Runs().Stop(t.Context(), "t1"))
		})
	}
}
