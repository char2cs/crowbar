package reconcile_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/reconcilefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/renderfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
)

type reconcileRunnerCase struct {
	name       string
	Rows       []ledger.Row
	wantReaped []string
}

func (c reconcileRunnerCase) run(
	t *testing.T,
) {
	t.Helper()
	store := haltfix.StoreWith(t, c.Rows)
	dirs := &renderfix.FakeDirs{}
	stale := halt.NewStopStale(store, resumefix.LiveWith(t, nil))
	err := reconcile.NewRunner(store, stale, dirs, renderfix.FakePaths{}, "home").Settle(context.Background(), "t1")
	require.NoError(t, err)
	require.Equal(t, c.wantReaped, dirs.Reaped)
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
			Rows:       []ledger.Row{reconcilefix.StartedRow(t, "r1")},
			wantReaped: []string{filepath.Join("home", "runners", "t1", "r1", "claude")},
		},
		{name: "work left by the last run is stopped", Rows: haltfix.RunningTurnRows(t, "r0")},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
