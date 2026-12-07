package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func started(
	t *testing.T,
	runnerID string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindRunnerStarted, "", transcript.RunnerStarted{RunnerID: runnerID, Provider: "claude"})
}

func exited(
	t *testing.T,
	runnerID,
	reason string,
	code int,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindRunnerExited, "", transcript.RunnerExited{RunnerID: runnerID, Reason: reason, ExitCode: code})
}

func TestFold_LiveRunnerAndLastExit(t *testing.T) {
	rows := sequenced(t, started(t, "r1"), exited(t, "r1", "stopped", 0), started(t, "r2"))
	st := transcript.Fold("c1", rows)

	live, ok := st.LiveRunner()
	require.True(t, ok)
	assert.Equal(t, "r2", live.RunnerID)
	assert.Equal(t, "claude", live.Provider)
	last, ok := st.LastExit()
	require.True(t, ok)
	assert.Equal(t, transcript.RunnerExit{RunnerID: "r1", Reason: "stopped", At: rows[1].At}, last)
	assert.True(t, st.HasOpenWork(), "a live runner is unfinished work")

	end := exited(t, "r2", "exited", 143)
	end.Seq = 4
	st.Apply(end)
	_, ok = st.LiveRunner()
	assert.False(t, ok)
	last, ok = st.LastExit()
	require.True(t, ok)
	assert.Equal(t, "exited", last.Reason)
	assert.Equal(t, 143, last.ExitCode)
	assert.False(t, st.HasOpenWork())
}

func TestFold_AnExitOfAnotherRunnerKeepsTheLiveOne(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t, started(t, "r2"), exited(t, "r1", "displaced", 0)))

	live, ok := st.LiveRunner()
	require.True(t, ok)
	assert.Equal(t, "r2", live.RunnerID)
	last, ok := st.LastExit()
	require.True(t, ok)
	assert.Equal(t, "r1", last.RunnerID)
}

func TestFold_LastLaunchIsTheNewestRunnerOfThatProvider(t *testing.T) {
	codex := row(t, transcript.KindRunnerStarted, "", transcript.RunnerStarted{RunnerID: "r2", Provider: "codex"})
	st := transcript.Fold("c1", sequenced(t, started(t, "r1"), codex, started(t, "r3")))

	assert.Equal(t, "r2", st.LastLaunch("codex").RunnerID)
	assert.Equal(t, "r3", st.LastLaunch("claude").RunnerID)
	assert.Zero(t, st.LastLaunch("gemini"))
}

func TestFold_NoRunnerHasNoExit(t *testing.T) {
	st := transcript.Fold("c1", nil)
	_, ok := st.LiveRunner()
	assert.False(t, ok)
	_, ok = st.LastExit()
	assert.False(t, ok)
}

func TestCheck_RunnerRowsNameTheirRunner(t *testing.T) {
	for name, r := range map[string]transcript.Row{
		"started without a runner":   row(t, transcript.KindRunnerStarted, "", transcript.RunnerStarted{Provider: "claude"}),
		"started without a provider": row(t, transcript.KindRunnerStarted, "", transcript.RunnerStarted{RunnerID: "r1"}),
		"exited without a runner":    row(t, transcript.KindRunnerExited, "", transcript.RunnerExited{Reason: "exited"}),
		"exited without a reason":    row(t, transcript.KindRunnerExited, "", transcript.RunnerExited{RunnerID: "r1"}),
	} {
		require.ErrorIs(t, transcript.Check(transcript.State{}, r), transcript.ErrMalformedRow, name)
	}
	require.NoError(t, transcript.Check(transcript.State{}, started(t, "r1")))
	require.NoError(t, transcript.Check(transcript.State{}, exited(t, "r1", "exited", 0)))
}

func TestExit_EndsTheRunnerAndSettlesOnlyWhatItCarried(t *testing.T) {
	rows, err := transcript.Exit(carriedPrompts(t), transcript.RunnerExited{RunnerID: "run-1", Reason: "stopped"}, transcript.ReasonDaemonRestart)

	require.NoError(t, err)
	require.NotEmpty(t, rows)
	assert.Equal(t, transcript.KindRunnerExited, rows[0].Kind)
	assert.Equal(t, []transcript.PromptSettled{{RequestID: "r1", Reason: transcript.ReasonDaemonRestart}}, settled(t, rows[1:]),
		"only the pending prompt run-1 carried; r3 was delivered")
}

func TestFold_ARunnersExitClosesOnlyWhatItRan(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		started(t, "r1"), turnStarted(t, "T1", "r1"),
		scoped(t, transcript.KindSubagent, "T1", "S1", transcript.SubagentBody{Phase: transcript.SubagentStart}),
		turnEnded(t, "T1", transcript.TurnEnded{Status: "done", RunnerID: "r1"}),
		started(t, "r2"), turnStarted(t, "T2", "r2"),
		scoped(t, transcript.KindSubagent, "T2", "S2", transcript.SubagentBody{Phase: transcript.SubagentStart}),
		row(t, transcript.KindAsk, "T2", transcript.Ask{AskID: "A2", Event: "permission"}),
		exited(t, "r1", "exited", 0),
	))

	assert.Len(t, st.PendingAsks(), 1, "r2's ask outlives r1's exit")
	assert.True(t, st.ScopeWaits("S2"))
	assert.True(t, st.ScopeOpen("S1"), "its late reports still reach it")
	s1, _ := st.SubagentOf("S1")
	assert.Equal(t, transcript.SubagentInterrupted, s1.Status, "its runner is gone")

	end := exited(t, "r2", "exited", 0)
	end.Seq = st.Head() + 1
	st.Apply(end)
	assert.Empty(t, st.PendingAsks())
	assert.False(t, st.ScopeWaits("S2"))
}
