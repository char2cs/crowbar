package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestReconcileBootRun(t *testing.T) {
	applying := moveRow(t, ledger.Move{Phase: ledger.MoveApplying, RequestID: "m1", To: "f1"})
	tests := []struct {
		name         string
		sweep        fakeSweep
		rows         []ledger.Row
		applyErr     error
		leftoversErr error
		wantApplied  []string
		wantReaped   int
		wantErr      string
	}{
		{
			name: "a crashed run is settled and its move repaired", sweep: fakeSweep{open: []string{"t1"}},
			rows: []ledger.Row{startedRow(t, "r1"), applying}, wantApplied: []string{"t1/m1"}, wantReaped: 1,
		},
		{name: "nothing open settles nothing", sweep: fakeSweep{}},
		{
			name: "every failure is reported", sweep: fakeSweep{open: []string{"t1"}}, rows: []ledger.Row{applying},
			applyErr: errors.New("path gone"), wantApplied: []string{"t1/m1"}, wantErr: "path gone",
		},
		{name: "a failed leftover sweep is reported", leftoversErr: errors.New("mcp gone"), wantErr: "mcp gone"},
		{name: "a failed sweep is reported", sweep: fakeSweep{err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := storeWith(t, tc.rows)
			dirs := &fakeDirs{}
			applier := &fakeMoveApplier{applyErr: tc.applyErr}
			stale := lifecycle.NewStopStale(store, liveWith(t, nil))
			boot := lifecycle.NewReconcileBoot(
				fakeLeftovers{err: tc.leftoversErr},
				tc.sweep,
				lifecycle.NewReconcileRunner(store, stale, dirs, fakePaths{}, "home"),
				lifecycle.NewReconcileMoves(store, applier),
				lifecycle.NewReconcileCompactions(tc.sweep, store),
			)
			err := boot.Run(context.Background())
			requireFailure(t, err, tc.wantErr)
			require.Equal(t, tc.wantApplied, applier.applied)
			require.Len(t, dirs.reaped, tc.wantReaped)
		})
	}
}

type fakeLeftovers struct{ err error }

func (f fakeLeftovers) Sweep(context.Context) error {
	return f.err
}
