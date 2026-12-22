package handoffcorpus

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type LedgerFake map[string][]row.Row

func (l LedgerFake) Rows(
	_ context.Context,
	chatID string,
) (
	[]row.Row,
	error,
) {
	return l[chatID], nil
}

func MoveRow(
	t *testing.T,
	branch string,
	base string,
	to string,
) (
	made ledgerrow.Row,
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
	made ledgerrow.Row,
) {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"phase": phase, "requestId": requestID, "branchOut": to == "", "branch": branch, "base": base, "to": to,
	})
	require.NoError(t, err)
	return ledgerrow.Row{ChatID: "c1", Seq: seq, Kind: ledgerrow.KindMove, Body: body}
}
