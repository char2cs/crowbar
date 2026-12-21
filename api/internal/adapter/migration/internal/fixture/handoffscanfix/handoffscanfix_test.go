package handoffscanfix_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
)

func TestMoveRow_IsARequestedMove(t *testing.T) {
	row := handoffscanfix.MoveRow(t, "feat", "main", "")

	assert.Equal(t, ledger.KindMove, row.Kind)
	assert.JSONEq(t, `{"phase":"requested","requestId":"req","branchOut":true,"branch":"feat","base":"main","to":""}`, string(row.Body))
}

func TestLegacyMoveRow_CarriesItsSequence(t *testing.T) {
	row := handoffscanfix.LegacyMoveRow(t, 7, "r", ledger.MoveRequested, "", "", "f1")

	assert.Equal(t, int64(7), row.Seq)
	assert.Contains(t, string(row.Body), `"to":"f1"`)
}
