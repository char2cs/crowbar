package lifecycle_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func startedRow(
	t *testing.T,
	runnerID string,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{RunnerID: runnerID, Provider: "claude"})
	require.NoError(t, err)
	return row
}

type reconcileRunnerCase struct {
	name       string
	rows       []ledger.Row
	wantReaped []string
}

func (c reconcileRunnerCase) run(
	t *testing.T,
) {
	t.Helper()
	store := storeWith(t, c.rows)
	dirs := &fakeDirs{}
	stale := lifecycle.NewStopStale(store, liveWith(t, nil))
	err := lifecycle.NewReconcileRunner(store, stale, dirs, fakePaths{}, "home").Settle(context.Background(), "t1")
	require.NoError(t, err)
	require.Equal(t, c.wantReaped, dirs.reaped)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	_, live := st.LiveRunner()
	require.False(t, live)
	require.False(t, st.Busy())
}

func TestReconcileRunnerSettle(t *testing.T) {
	tests := []reconcileRunnerCase{
		{name: "an idle thread is untouched"},
		{
			name:       "a runner left by the last run is ended and its directory reaped",
			rows:       []ledger.Row{startedRow(t, "r1")},
			wantReaped: []string{filepath.Join("home", "runners", "t1", "r1", "claude")},
		},
		{name: "work left by the last run is stopped", rows: runningTurnRows(t, "r0")},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
