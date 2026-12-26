package runner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerrunner "github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
)

func started(
	t *testing.T,
	runnerID,
	provider string,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindRunnerStarted, "", "", ledgerrunner.Started{RunnerID: runnerID, Provider: provider})
	require.NoError(t, err)
	return r
}

func exited(
	t *testing.T,
	runnerID,
	reason string,
	code int,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindRunnerExited, "", "", ledgerrunner.Exited{RunnerID: runnerID, Reason: reason, ExitCode: code})
	require.NoError(t, err)
	return r
}

func TestRunnerBook_LiveRunnerAndLastExit(t *testing.T) {
	var b ledgerrunner.Book
	b.Start(started(t, "r1", "claude"))
	first := exited(t, "r1", "stopped", 0)
	id, ok := b.Exit(first)
	require.True(t, ok)
	assert.Equal(t, "r1", id)
	b.Start(started(t, "r2", "claude"))

	live, ok := b.Live()
	require.True(t, ok)
	assert.Equal(t, "r2", live.RunnerID)
	assert.Equal(t, "claude", live.Provider)
	last, ok := b.LastExit()
	require.True(t, ok)
	assert.Equal(t, ledgerrunner.Exit{RunnerID: "r1", Reason: "stopped", At: first.At}, last)

	_, ok = b.Exit(exited(t, "r2", "exited", 143))
	require.True(t, ok)
	_, ok = b.Live()
	assert.False(t, ok)
	last, ok = b.LastExit()
	require.True(t, ok)
	assert.Equal(t, "exited", last.Reason)
	assert.Equal(t, 143, last.ExitCode)
}

func TestRunnerBook_AnExitOfAnotherRunnerKeepsTheLiveOne(t *testing.T) {
	var b ledgerrunner.Book
	b.Start(started(t, "r2", "claude"))

	b.Exit(exited(t, "r1", "displaced", 0))

	live, ok := b.Live()
	require.True(t, ok)
	assert.Equal(t, "r2", live.RunnerID)
	last, ok := b.LastExit()
	require.True(t, ok)
	assert.Equal(t, "r1", last.RunnerID)
}

func TestRunnerBook_LastLaunchIsTheNewestRunnerOfThatProvider(t *testing.T) {
	var b ledgerrunner.Book
	b.Start(started(t, "r1", "claude"))
	b.Start(started(t, "r2", "codex"))
	b.Start(started(t, "r3", "claude"))

	assert.Equal(t, "r2", b.LastLaunch("codex").RunnerID)
	assert.Equal(t, "r3", b.LastLaunch("claude").RunnerID)
	assert.Zero(t, b.LastLaunch("gemini"))
}

func TestRunnerBook_NoRunnerHasNoExit(t *testing.T) {
	var b ledgerrunner.Book

	_, ok := b.Live()
	assert.False(t, ok)
	_, ok = b.LastExit()
	assert.False(t, ok)
}

func TestRunnerBook_UndecodableRowsChangeNothing(t *testing.T) {
	var b ledgerrunner.Book

	b.Start(ledgerrow.Row{Kind: ledgerrow.KindRunnerStarted, Body: []byte("{")})
	_, ok := b.Exit(ledgerrow.Row{Kind: ledgerrow.KindRunnerExited, Body: []byte("{")})

	assert.False(t, ok)
	_, live := b.Live()
	assert.False(t, live)
}

func TestRunnerBook_CloneIsIndependentOfTheOriginal(t *testing.T) {
	var b ledgerrunner.Book
	b.Start(started(t, "r1", "claude"))
	clone := b.Clone()

	b.Start(started(t, "r2", "claude"))

	assert.Equal(t, "r1", clone.LastLaunch("claude").RunnerID)
}
