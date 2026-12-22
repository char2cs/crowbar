package handoffscanfix

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/stretchr/testify/require"
)

func MoveRow(
	t *testing.T,
	branch string,
	base string,
	to string,
) (
	row ledgerrow.Row,
) {
	t.Helper()
	return LegacyMoveRow(t, 1, "req", move.Requested, branch, base, to)
}

func LegacyMoveRow(
	t *testing.T,
	seq int64,
	requestID string,
	phase string,
	branch string,
	base string,
	to string,
) (
	row ledgerrow.Row,
) {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"phase": phase, "requestId": requestID, "branchOut": to == "", "branch": branch, "base": base, "to": to,
	})
	require.NoError(t, err)
	return ledgerrow.Row{ChatID: "c1", Seq: seq, Kind: ledgerrow.KindMove, Body: body}
}
