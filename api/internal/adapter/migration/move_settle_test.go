package migration

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestMoveImpl_SettlesTheLedgerAsDevelopDid(t *testing.T) {
	garbled := ledger.Row{ChatID: "c2", Seq: 3, Kind: ledger.KindMove, Body: []byte("not json")}
	other := ledger.Row{ChatID: "c2", Seq: 1, Kind: ledger.KindMarker, Body: []byte(`{"phase":"requested","to":"w3"}`)}
	tests := map[string]struct {
		rows []ledger.Row
		want map[thread.ID]string
	}{
		"a request nothing settled": {
			rows: plainMove(t, "w3"),
			want: map[thread.ID]string{"c2": "w3"},
		},
		"an applying move": {
			rows: []ledger.Row{legacyMoveRow(t, 1, "req", ledger.MoveApplying, "", "", "w3")},
			want: map[thread.ID]string{"c2": "w3"},
		},
		"a newer request replaces the pending one": {
			rows: []ledger.Row{
				legacyMoveRow(t, 1, "a", ledger.MoveRequested, "", "", "w3"),
				legacyMoveRow(t, 2, "b", ledger.MoveRequested, "", "", "w1"),
			},
			want: map[thread.ID]string{"c2": "w1"},
		},
		"a settled request": {
			rows: []ledger.Row{
				legacyMoveRow(t, 1, "a", ledger.MoveRequested, "", "", "w3"),
				legacyMoveRow(t, 2, "a", ledger.MoveCancelled, "", "", "w3"),
			},
			want: map[thread.ID]string{},
		},
		"a settlement of another request": {
			rows: []ledger.Row{
				legacyMoveRow(t, 1, "a", ledger.MoveRequested, "", "", "w3"),
				legacyMoveRow(t, 2, "z", ledger.MoveFailed, "", "", "w3"),
			},
			want: map[thread.ID]string{"c2": "w3"},
		},
		"a branch-out is left to the hand-off": {
			rows: []ledger.Row{legacyMoveRow(t, 1, "a", ledger.MoveRequested, "feat", "abc", "")},
			want: map[thread.ID]string{},
		},
		"a row that does not decode": {
			rows: []ledger.Row{garbled},
			want: map[thread.ID]string{},
		},
		"a row of another kind": {
			rows: []ledger.Row{other},
			want: map[thread.ID]string{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			moves := newRecordedMoves()

			require.NoError(t, runMoves(t, h, newThreadsCorpus(t, h), handoffLedger{"c2": tc.rows}, moves))

			assert.Equal(t, tc.want, moves.moves)
		})
	}
}
