package handoffscanfix

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func MoveRow(
	t *testing.T,
	branch string,
	base string,
	to string,
) (
	row ledger.Row,
) {
	t.Helper()
	return LegacyMoveRow(t, 1, "req", ledger.MoveRequested, branch, base, to)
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
	row ledger.Row,
) {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"phase": phase, "requestId": requestID, "branchOut": to == "", "branch": branch, "base": base, "to": to,
	})
	require.NoError(t, err)
	return ledger.Row{ChatID: "c1", Seq: seq, Kind: ledger.KindMove, Body: body}
}
