package handoffscanfix_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestMoveRow_IsARequestedMove(t *testing.T) {
	row := handoffscanfix.MoveRow(t, "feat", "main", "")

	assert.Equal(t, ledgerrow.KindMove, row.Kind)
	assert.JSONEq(t, `{"phase":"requested","requestId":"req","branchOut":true,"branch":"feat","base":"main","to":""}`, string(row.Body))
}

func TestLegacyMoveRow_CarriesItsSequence(t *testing.T) {
	row := handoffscanfix.LegacyMoveRow(t, 7, "r", ledgermove.Requested, "", "", "f1")

	assert.Equal(t, int64(7), row.Seq)
	assert.Contains(t, string(row.Body), `"to":"f1"`)
}
