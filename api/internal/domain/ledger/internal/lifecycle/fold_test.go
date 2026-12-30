package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/internal/lifecycle"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func newRow[B any](
	t *testing.T,
	kind ledgerrow.Kind,
	turnID,
	scope string,
	seq int64,
	body B,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(kind, turnID, scope, body)
	require.NoError(t, err)
	r.Seq = seq
	return r
}

func start(
	t *testing.T,
	f *lifecycle.Fold,
	turnID,
	runnerID string,
	seq int64,
) (gone string) {
	t.Helper()
	body := ledgerturn.Started{RunnerID: runnerID, ProviderTurnID: "p-" + turnID}
	return f.Start(newRow(t, ledgerrow.KindTurnStarted, turnID, "", seq, body), body)
}

func end(
	t *testing.T,
	turnID string,
	seq int64,
	body ledgerturn.Ended,
) ledgerrow.Row {
	t.Helper()
	return newRow(t, ledgerrow.KindTurnEnded, turnID, "", seq, body)
}

func TestFold_TurnLifecycle(t *testing.T) {
	var f lifecycle.Fold
	body := ledgerturn.Started{RequestID: "r1", RunnerID: "run-1", ProviderTurnID: "p1"}
	started := newRow(t, ledgerrow.KindTurnStarted, "T1", "", 2, body)
	f.Start(started, body)

	running, ok := f.Running()
	require.True(t, ok)
	assert.Equal(t, ledgerturn.Turn{
		ID: "T1", ProviderTurnID: "p1", RunnerID: "run-1", RequestID: "r1",
		Status: ledgerturn.StatusRunning, StartedAt: started.At,
	}, running)

	assert.True(t, f.End(end(t, "T1", 3, ledgerturn.Ended{Status: "done", Effort: "high"})))
	_, ok = f.Running()
	assert.False(t, ok)
	last, has := f.Last()
	assert.True(t, has)
	assert.Equal(t, ledgerturn.StatusDone, last.Status)
	assert.Equal(t, "high", f.Effort())

	assert.False(t, f.End(end(t, "T1", 4, ledgerturn.Ended{Status: "interrupted", Reason: ledgerturn.ReasonStopped})), "a late close changes nothing")
	last, _ = f.Last()
	assert.Equal(t, ledgerturn.StatusDone, last.Status)

	start(t, &f, "T2", "run-1", 5)
	failed := newRow(t, ledgerrow.KindTurnFailed, "T2", "", 6, ledgerturn.Failed{Reason: "usage_limit", Detail: "limit reached"})
	assert.True(t, f.Fail(failed))
	_, ok = f.Running()
	assert.False(t, ok, "T2 failed")
}

func TestFold_ACloseOfAnotherTurnKeepsTheRunningOne(t *testing.T) {
	var f lifecycle.Fold
	start(t, &f, "T1", "run-1", 1)

	assert.False(t, f.End(end(t, "T9", 2, ledgerturn.Ended{Status: "done"})))
	assert.False(t, f.Fail(newRow(t, ledgerrow.KindTurnFailed, "T9", "", 3, ledgerturn.Failed{Reason: "overloaded"})))
	assert.False(t, f.End(end(t, "T1", 4, ledgerturn.Ended{Status: "running"})))
	assert.False(t, f.End(end(t, "T1", 5, ledgerturn.Ended{Status: "failed"})))
	assert.False(t, f.End(ledgerrow.Row{Kind: ledgerrow.KindTurnEnded, TurnID: "T1", Body: []byte("{")}))
	assert.False(t, f.Fail(ledgerrow.Row{Kind: ledgerrow.KindTurnFailed, TurnID: "T1", Body: []byte("{")}))
	running, ok := f.Running()
	require.True(t, ok)
	assert.Equal(t, "T1", running.ID)
	assert.Equal(t, ledgerturn.StatusRunning, running.Status)

	scoped := newRow(t, ledgerrow.KindTurnEnded, "T1", "sub-1", 6, ledgerturn.Ended{Status: "done"})
	assert.False(t, f.End(scoped), "a subagent scope's close is not the main turn's")
	_, ok = f.Running()
	assert.True(t, ok)
}

func TestFold_ATurnStartedOverAnOpenTurnIsLate(t *testing.T) {
	var f lifecycle.Fold
	start(t, &f, "T1", "run-1", 1)

	assert.False(t, f.Starts(newRow(t, ledgerrow.KindTurnStarted, "T2", "", 2, ledgerturn.Started{})))
	assert.True(t, f.Starts(newRow(t, ledgerrow.KindTurnStarted, "T2", "agent", 2, ledgerturn.Started{})), "a scope's turn is never late")

	f.End(end(t, "T1", 3, ledgerturn.Ended{Status: "done"}))
	assert.False(t, f.Starts(newRow(t, ledgerrow.KindTurnStarted, "T1", "", 4, ledgerturn.Started{})), "a closed turn never reopens")
	assert.True(t, f.Starts(newRow(t, ledgerrow.KindTurnStarted, "T2", "", 4, ledgerturn.Started{})))
}

func TestFold_ASessionIsNamedOnlyWhenItsPersistingTurnIsDone(t *testing.T) {
	cases := []struct {
		name     string
		persists string
		status   string
		closes   bool
	}{
		{"persisted at end and done", ledgerturn.PersistsEnd, "done", true},
		{"persisted at end and interrupted", ledgerturn.PersistsEnd, "interrupted", false},
		{"persisted at start and done", ledgerturn.PersistsStart, "done", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var f lifecycle.Fold
			body := ledgerturn.Started{RunnerID: "run-1", Provider: "p1", SessionID: "S1", Persists: tc.persists}
			f.Start(newRow(t, ledgerrow.KindTurnStarted, "T1", "", 1, body), body)
			f.End(end(t, "T1", 2, ledgerturn.Ended{Status: tc.status}))

			provider, sessionID, closes := f.Session()

			assert.Equal(t, "p1", provider)
			assert.Equal(t, "S1", sessionID)
			assert.Equal(t, tc.closes, closes)
		})
	}
}

func TestFold_KeysOutlastOnlyTheTwoNewestTurns(t *testing.T) {
	var f lifecycle.Fold
	assert.Empty(t, start(t, &f, "T1", "run-1", 1))
	assert.Empty(t, start(t, &f, "T2", "run-1", 2))
	got, ok := f.Provider("p-T1")
	require.True(t, ok)
	assert.Equal(t, "T1", got, "the turn before the newest is kept")

	assert.Equal(t, "T1", start(t, &f, "T3", "run-1", 3))

	_, ok = f.Provider("p-T1")
	assert.False(t, ok)
	_, ok = f.Provider("")
	assert.False(t, ok, "no id names no turn")
}

func TestFold_RanOnNamesTheRunnerAKeptTurnRanOn(t *testing.T) {
	var f lifecycle.Fold
	start(t, &f, "T1", "r1", 1)

	assert.True(t, f.RanOn("T1", "r1"))
	assert.False(t, f.RanOn("T1", "r2"))
	assert.True(t, f.RanOn("T-forgotten", "r2"), "a turn no longer kept is not held against any runner")
	turnID, ok := f.Runner("r1")
	assert.True(t, ok)
	assert.Equal(t, "T1", turnID)
	_, ok = f.Runner("")
	assert.False(t, ok)
}

func TestFold_BeforeNamesThePreviousTurnOfTheSameRunner(t *testing.T) {
	var f lifecycle.Fold
	start(t, &f, "T1", "r1", 1)
	start(t, &f, "T2", "r1", 2)

	prev, ok := f.Before("T2")
	assert.True(t, ok)
	assert.Equal(t, "T1", prev)
	_, ok = f.Before("T1")
	assert.False(t, ok, "the oldest kept turn has no predecessor")

	start(t, &f, "T3", "r2", 3)
	_, ok = f.Before("T3")
	assert.False(t, ok, "another runner's turn is no predecessor")
}

func TestFold_MovedNamesTheRowsThatOpenedAndClosedTheTurn(t *testing.T) {
	var f lifecycle.Fold
	start(t, &f, "T1", "r1", 1)
	f.End(end(t, "T1", 4, ledgerturn.Ended{Status: "done"}))

	row := func(
		seq int64,
		scope string,
	) ledgerrow.Row {
		return ledgerrow.Row{TurnID: "T1", Seq: seq, Scope: scope}
	}

	assert.True(t, f.Moved(row(1, "")))
	assert.True(t, f.Moved(row(4, "")))
	assert.False(t, f.Moved(row(2, "")))
	assert.False(t, f.Moved(row(1, "agent")))
}

func TestFold_OfNamesTheTurnAnEventIsAbout(t *testing.T) {
	var f lifecycle.Fold
	start(t, &f, "T1", "r1", 1)

	id, running, closed := f.Of("r1", "p-T1")
	assert.Equal(t, "T1", id)
	assert.True(t, running)
	assert.False(t, closed)

	f.End(end(t, "T1", 2, ledgerturn.Ended{Status: "done"}))
	id, running, closed = f.Of("r1", "p-T1")
	assert.Equal(t, "T1", id)
	assert.False(t, running)
	assert.True(t, closed)

	id, running, closed = f.Of("r9", "unknown")
	assert.NotEmpty(t, id, "an event about no known turn gets a fresh one")
	assert.False(t, running)
	assert.False(t, closed)
}

func TestFold_CloneIsIndependentOfTheOriginal(t *testing.T) {
	var f lifecycle.Fold
	start(t, &f, "T1", "r1", 1)
	clone := f.Clone()

	start(t, &f, "T2", "r1", 2)
	start(t, &f, "T3", "r1", 3)

	_, ok := clone.Provider("p-T1")
	assert.True(t, ok, "a clone must not see turns started on its original")
}

func TestFold_AClosedTurnKeepsWhyItEnded(t *testing.T) {
	tests := []struct {
		name   string
		close  func(f *lifecycle.Fold) bool
		status ledgerturn.Status
		reason string
		detail string
		kind   string
	}{
		{
			name: "stopped by a person",
			close: func(f *lifecycle.Fold) bool {
				return f.End(newRow(t, ledgerrow.KindTurnEnded, "T1", "", 2, ledgerturn.Ended{Status: "interrupted", Reason: ledgerturn.ReasonStopped}))
			},
			status: ledgerturn.StatusInterrupted, reason: ledgerturn.ReasonStopped,
		},
		{
			name: "failed at the provider's limit",
			close: func(f *lifecycle.Fold) bool {
				return f.Fail(newRow(t, ledgerrow.KindTurnFailed, "T1", "", 2, ledgerturn.Failed{Reason: ledgerturn.ReasonTurnFailed, Detail: "resets at 15:00", Kind: "limit"}))
			},
			status: ledgerturn.StatusFailed, reason: ledgerturn.ReasonTurnFailed, detail: "resets at 15:00", kind: "limit",
		},
		{
			name: "done with no reason",
			close: func(f *lifecycle.Fold) bool {
				return f.End(newRow(t, ledgerrow.KindTurnEnded, "T1", "", 2, ledgerturn.Ended{Status: "done"}))
			},
			status: ledgerturn.StatusDone,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var f lifecycle.Fold
			start(t, &f, "T1", "run-1", 1)

			require.True(t, tc.close(&f))

			got, ok := f.Last()
			require.True(t, ok)
			assert.Equal(t, tc.status, got.Status)
			assert.Equal(t, tc.reason, got.Reason)
			assert.Equal(t, tc.detail, got.Detail)
			assert.Equal(t, tc.kind, got.Kind)
		})
	}
}
