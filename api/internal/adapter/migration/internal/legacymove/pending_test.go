package legacymove_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestMoveImpl_SettlesTheLedgerAsDevelopDid(t *testing.T) {
	garbled := ledger.Row{ChatID: "c2", Seq: 3, Kind: ledger.KindMove, Body: []byte("not json")}
	other := ledger.Row{ChatID: "c2", Seq: 1, Kind: ledger.KindMarker, Body: []byte(`{"phase":"requested","to":"w3"}`)}
	tests := map[string]struct {
		rows []ledger.Row
		want map[domain.ThreadID]string
	}{
		"a request nothing settled": {
			rows: movefix.PlainMove(t, "w3"),
			want: map[domain.ThreadID]string{"c2": "w3"},
		},
		"an applying move": {
			rows: []ledger.Row{handoffscanfix.LegacyMoveRow(t, 1, "req", ledger.MoveApplying, "", "", "w3")},
			want: map[domain.ThreadID]string{"c2": "w3"},
		},
		"a newer request replaces the pending one": {
			rows: []ledger.Row{
				handoffscanfix.LegacyMoveRow(t, 1, "a", ledger.MoveRequested, "", "", "w3"),
				handoffscanfix.LegacyMoveRow(t, 2, "b", ledger.MoveRequested, "", "", "w1"),
			},
			want: map[domain.ThreadID]string{"c2": "w1"},
		},
		"a settled request": {
			rows: []ledger.Row{
				handoffscanfix.LegacyMoveRow(t, 1, "a", ledger.MoveRequested, "", "", "w3"),
				handoffscanfix.LegacyMoveRow(t, 2, "a", ledger.MoveCancelled, "", "", "w3"),
			},
			want: map[domain.ThreadID]string{},
		},
		"a settlement of another request": {
			rows: []ledger.Row{
				handoffscanfix.LegacyMoveRow(t, 1, "a", ledger.MoveRequested, "", "", "w3"),
				handoffscanfix.LegacyMoveRow(t, 2, "z", ledger.MoveFailed, "", "", "w3"),
			},
			want: map[domain.ThreadID]string{"c2": "w3"},
		},
		"a branch-out is left to the hand-off": {
			rows: []ledger.Row{handoffscanfix.LegacyMoveRow(t, 1, "a", ledger.MoveRequested, "feat", "abc", "")},
			want: map[domain.ThreadID]string{},
		},
		"a row that does not decode": {
			rows: []ledger.Row{garbled},
			want: map[domain.ThreadID]string{},
		},
		"a row of another kind": {
			rows: []ledger.Row{other},
			want: map[domain.ThreadID]string{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			moves := movefix.NewRecordedMoves()

			require.NoError(t, movefix.RunMoves(t, h, threadfix.NewThreadsCorpus(t, h), handofffix.LedgerFake{"c2": tc.rows}, moves))

			assert.Equal(t, tc.want, moves.Moves)
		})
	}
}
