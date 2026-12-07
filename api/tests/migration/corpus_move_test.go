package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMovesLeaveRequestedAndCompletedRows(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	ledger := stateFile(home, "store", "chat_ledger.db")
	body := "json_extract(CAST(body AS TEXT), "
	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"pending branch-outs", "SELECT COUNT(*) FROM chat_ledger WHERE kind = 'move' AND " + body + "'$.branchOut') = 1", counts.PendingBranchOuts},
		{"requested plain moves", "SELECT COUNT(*) FROM chat_ledger WHERE kind = 'move' AND " + body + "'$.phase') = 'requested' AND " + body + "'$.branchOut') IS NULL", counts.PendingMoves + 1},
		{"completed moves", "SELECT COUNT(*) FROM chat_ledger WHERE kind = 'move' AND " + body + "'$.phase') = 'done'", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, count(t, ledger, tc.query))
		})
	}
}
