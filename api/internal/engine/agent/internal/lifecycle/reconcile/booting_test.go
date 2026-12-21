package reconcile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile/repair"
)

func TestReconcileBootRun(t *testing.T) {
	applying := reconcile.MoveRow(t, runner.Move{Phase: runner.MoveApplying, RequestID: "m1", To: "f1"})
	tests := []struct {
		name         string
		sweep        reconcile.FakeSweep
		Rows         []ledger.Row
		ApplyErr     error
		leftoversErr error
		wantApplied  []string
		wantReaped   int
		wantErr      string
	}{
		{
			name: "a crashed run is settled and its move repaired", sweep: reconcile.FakeSweep{Open: []string{"t1"}},
			Rows: []ledger.Row{reconcile.StartedRow(t, "r1"), applying}, wantApplied: []string{"t1/m1"}, wantReaped: 1,
		},
		{name: "nothing open settles nothing", sweep: reconcile.FakeSweep{}},
		{
			name: "every failure is reported", sweep: reconcile.FakeSweep{Open: []string{"t1"}}, Rows: []ledger.Row{applying},
			ApplyErr: errors.New("path gone"), wantApplied: []string{"t1/m1"}, wantErr: "path gone",
		},
		{name: "a failed leftover sweep is reported", leftoversErr: errors.New("mcp gone"), wantErr: "mcp gone"},
		{name: "a failed sweep is reported", sweep: reconcile.FakeSweep{Err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := reconcile.StoreWith(t, tc.Rows)
			dirs := &reconcile.FakeDirs{}
			applier := &reconcile.FakeMoveApplier{ApplyErr: tc.ApplyErr}
			stale := settle.NewStopStale(store, reconcile.LiveWith(t, nil))
			boot := reconcile.NewBoot(
				fakeLeftovers{Err: tc.leftoversErr}.Sweep,
				tc.sweep,
				reconcile.NewSettle(store, stale.Settle, dirs, reconcile.FakePaths{}, "home"),
				repair.NewMoves(store, applier).Repair,
				repair.NewCompactions(tc.sweep, store).End,
			)
			err := boot.Run(context.Background())
			reconcile.RequireFailure(t, err, tc.wantErr)
			require.Equal(t, tc.wantApplied, applier.Applied)
			require.Len(t, dirs.Reaped, tc.wantReaped)
		})
	}
}

type fakeLeftovers struct{ Err error }

func (f fakeLeftovers) Sweep(context.Context) error {
	return f.Err
}
