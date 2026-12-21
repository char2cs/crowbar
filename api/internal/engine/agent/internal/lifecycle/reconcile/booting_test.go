package reconcile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/reconcilefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/renderfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/unviewedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/waitfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
)

func TestReconcileBootRun(t *testing.T) {
	applying := unviewedfix.MoveRow(t, runner.Move{Phase: runner.MoveApplying, RequestID: "m1", To: "f1"})
	tests := []struct {
		name         string
		sweep        waitfix.FakeSweep
		Rows         []ledger.Row
		ApplyErr     error
		leftoversErr error
		wantApplied  []string
		wantReaped   int
		wantErr      string
	}{
		{
			name: "a crashed run is settled and its move repaired", sweep: waitfix.FakeSweep{Open: []string{"t1"}},
			Rows: []ledger.Row{reconcilefix.StartedRow(t, "r1"), applying}, wantApplied: []string{"t1/m1"}, wantReaped: 1,
		},
		{name: "nothing open settles nothing", sweep: waitfix.FakeSweep{}},
		{
			name: "every failure is reported", sweep: waitfix.FakeSweep{Open: []string{"t1"}}, Rows: []ledger.Row{applying},
			ApplyErr: errors.New("path gone"), wantApplied: []string{"t1/m1"}, wantErr: "path gone",
		},
		{name: "a failed leftover sweep is reported", leftoversErr: errors.New("mcp gone"), wantErr: "mcp gone"},
		{name: "a failed sweep is reported", sweep: waitfix.FakeSweep{Err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := haltfix.StoreWith(t, tc.Rows)
			dirs := &renderfix.FakeDirs{}
			applier := &movefix.FakeMoveApplier{ApplyErr: tc.ApplyErr}
			stale := halt.NewStopStale(store, resumefix.LiveWith(t, nil))
			boot := reconcile.NewBoot(
				fakeLeftovers{Err: tc.leftoversErr},
				tc.sweep,
				reconcile.NewRunner(store, stale, dirs, renderfix.FakePaths{}, "home"),
				reconcile.NewMoves(store, applier),
				reconcile.NewCompactions(tc.sweep, store),
			)
			err := boot.Run(context.Background())
			capabilityfix.RequireFailure(t, err, tc.wantErr)
			require.Equal(t, tc.wantApplied, applier.Applied)
			require.Len(t, dirs.Reaped, tc.wantReaped)
		})
	}
}

type fakeLeftovers struct{ Err error }

func (f fakeLeftovers) Sweep(context.Context) error {
	return f.Err
}
