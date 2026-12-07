package transcript_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func shellRow(
	t *testing.T,
	body transcript.ShellBody,
) transcript.Row {
	t.Helper()
	return scoped(t, transcript.KindShell, "T1", "", body)
}

func TestCheck_RefusesAMalformedShellRow(t *testing.T) {
	for name, body := range map[string]transcript.ShellBody{
		"no id":         {Phase: transcript.ShellStart},
		"unknown phase": {Phase: "pause", ShellID: "s"},
		"end no status": {Phase: transcript.ShellEnd, ShellID: "s"},
		"odd status":    {Phase: transcript.ShellEnd, ShellID: "s", Status: "exploded"},
		"odd kind":      {Phase: transcript.ShellStart, ShellID: "s", Kind: "daemon"},
		"empty note":    {Phase: transcript.ShellNote, ShellID: "s"},
	} {
		require.ErrorIs(t, transcript.Check(transcript.State{}, shellRow(t, body)), transcript.ErrMalformedRow, name)
	}
	assert.NoError(t, transcript.Check(transcript.State{}, shellRow(t, transcript.ShellBody{Phase: transcript.ShellStart, ShellID: "s"})))
	assert.NoError(t, transcript.Check(transcript.State{}, shellRow(t, transcript.ShellBody{Phase: transcript.ShellEnd, ShellID: "s", Status: transcript.ShellFailed})))
	assert.NoError(t, transcript.Check(transcript.State{}, shellRow(t, transcript.ShellBody{Phase: transcript.ShellStart, ShellID: "s", Kind: transcript.ShellKindMonitor})))
	assert.NoError(t, transcript.Check(transcript.State{}, shellRow(t, transcript.ShellBody{Phase: transcript.ShellNote, ShellID: "s", Tail: "line"})))
}

func TestFold_AStoppingShellStaysLiveUntilItEnds(t *testing.T) {
	start := transcript.ShellBody{Phase: transcript.ShellStart, ShellID: "s"}
	stopping := transcript.ShellBody{Phase: transcript.ShellStopping, ShellID: "s"}
	end := transcript.ShellBody{Phase: transcript.ShellEnd, ShellID: "s", Status: transcript.ShellStopped}
	require.NoError(t, transcript.Check(transcript.State{}, shellRow(t, stopping)))

	st := transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), shellRow(t, start), shellRow(t, stopping)))
	shell, _ := st.ShellOf("s")
	assert.True(t, shell.Live())
	assert.True(t, shell.Stopping)

	st = transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), shellRow(t, start), shellRow(t, stopping), shellRow(t, end)))
	shell, _ = st.ShellOf("s")
	assert.False(t, shell.Live())
}

func TestFold_AShellRunsUntilItsFirstEndAndKeepsNoChatBusy(t *testing.T) {
	start := transcript.ShellBody{Phase: transcript.ShellStart, ShellID: "s", Command: "make dev", Label: "dev"}
	st := transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), shellRow(t, start), ended(t, "T1")))

	shell, ok := st.ShellOf("s")
	require.True(t, ok)
	assert.True(t, shell.Live())
	assert.False(t, st.Busy(), "a shell is not the chat's work")

	st = transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), shellRow(t, start), ended(t, "T1"),
		shellRow(t, transcript.ShellBody{Phase: transcript.ShellEnd, ShellID: "s", Status: transcript.ShellFailed}),
		shellRow(t, transcript.ShellBody{Phase: transcript.ShellEnd, ShellID: "s", Status: transcript.ShellStopped})))
	shell, _ = st.ShellOf("s")
	assert.False(t, shell.Live())
	assert.Equal(t, transcript.ShellFailed, shell.Status, "its first end is its end")
}

func TestShellTail_KeepsTheEndOfTheOutputWithinItsBoundAtALineStart(t *testing.T) {
	assert.Equal(t, "a\nb", transcript.ShellTail("a\nb\n\n"))
	assert.Empty(t, transcript.ShellTail(""))

	long := strings.Repeat("0123456789\n", 400) + "last"
	tail := transcript.ShellTail(long)
	assert.LessOrEqual(t, len(tail), transcript.ShellTailBytes)
	assert.True(t, strings.HasSuffix(tail, "\nlast"))
	assert.True(t, strings.HasPrefix(tail, "0123456789"), "cut at a line start")
}

func TestFold_ARunnersExitStopsItsLiveShellsAndNoOthers(t *testing.T) {
	start := func(
		turn,
		id string,
	) transcript.Row {
		return row(t, transcript.KindShell, turn, transcript.ShellBody{Phase: transcript.ShellStart, ShellID: id})
	}
	st := transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), start("T1", "a"), ended(t, "T1"),
		row(t, transcript.KindTurnStarted, "T2", transcript.TurnStarted{RunnerID: "run-2"}), start("T2", "kept"),
		exited(t, "run-1", "crashed", 1)))

	a, _ := st.ShellOf("a")
	assert.Equal(t, transcript.ShellStopped, a.Status, "its process died with the runner")
	kept, _ := st.ShellOf("kept")
	assert.True(t, kept.Live(), "another runner's shell stays")
}

func TestFold_AShellKeepsItsSubagentAndTheRunningOnesAreListed(t *testing.T) {
	start := func(
		id,
		scope string,
	) transcript.Row {
		return scoped(t, transcript.KindShell, "T1", scope, transcript.ShellBody{Phase: transcript.ShellStart, ShellID: id})
	}
	st := transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), start("b", "agent-1"), start("a", ""), start("done", ""),
		shellRow(t, transcript.ShellBody{Phase: transcript.ShellEnd, ShellID: "done", Status: transcript.ShellFinished})))

	assert.Equal(t, []string{"a", "b"}, st.LiveShells())
	main, _ := st.ShellOf("a")
	delegated, _ := st.ShellOf("b")
	assert.Empty(t, main.Scope)
	assert.Equal(t, "agent-1", delegated.Scope)
}
