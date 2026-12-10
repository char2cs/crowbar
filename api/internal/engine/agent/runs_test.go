package agent_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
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
