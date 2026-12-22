package legacymove_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/threadfix"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestMoveImpl_SettlesTheLedgerAsDevelopDid(t *testing.T) {
	garbled := ledgerrow.Row{ChatID: "c2", Seq: 3, Kind: ledgerrow.KindMove, Body: []byte("not json")}
	other := ledgerrow.Row{ChatID: "c2", Seq: 1, Kind: ledgerrow.KindMarker, Body: []byte(`{"phase":"requested","to":"w3"}`)}
	tests := map[string]struct {
		rows []ledgerrow.Row
		want map[thread.ID]string
	}{
		"a request nothing settled": {
			rows: movefix.PlainMove(t, "w3"),
			want: map[thread.ID]string{"c2": "w3"},
		},
		"an applying move": {
			rows: []ledgerrow.Row{handoffscanfix.LegacyMoveRow(t, 1, "req", ledgermove.Applying, "", "", "w3")},
			want: map[thread.ID]string{"c2": "w3"},
		},
		"a newer request replaces the pending one": {
			rows: []ledgerrow.Row{
				handoffscanfix.LegacyMoveRow(t, 1, "a", ledgermove.Requested, "", "", "w3"),
				handoffscanfix.LegacyMoveRow(t, 2, "b", ledgermove.Requested, "", "", "w1"),
			},
			want: map[thread.ID]string{"c2": "w1"},
		},
		"a settled request": {
			rows: []ledgerrow.Row{
				handoffscanfix.LegacyMoveRow(t, 1, "a", ledgermove.Requested, "", "", "w3"),
				handoffscanfix.LegacyMoveRow(t, 2, "a", ledgermove.Cancelled, "", "", "w3"),
			},
			want: map[thread.ID]string{},
		},
		"a settlement of another request": {
			rows: []ledgerrow.Row{
				handoffscanfix.LegacyMoveRow(t, 1, "a", ledgermove.Requested, "", "", "w3"),
				handoffscanfix.LegacyMoveRow(t, 2, "z", ledgermove.Failed, "", "", "w3"),
			},
			want: map[thread.ID]string{"c2": "w3"},
		},
		"a branch-out is left to the hand-off": {
			rows: []ledgerrow.Row{handoffscanfix.LegacyMoveRow(t, 1, "a", ledgermove.Requested, "feat", "abc", "")},
			want: map[thread.ID]string{},
		},
		"a row that does not decode": {
			rows: []ledgerrow.Row{garbled},
			want: map[thread.ID]string{},
		},
		"a row of another kind": {
			rows: []ledgerrow.Row{other},
			want: map[thread.ID]string{},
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
