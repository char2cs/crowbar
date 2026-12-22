package movefix_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/movefix"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestPlainMove_IsOneRequestedMove(t *testing.T) {
	rows := movefix.PlainMove(t, "f1")

	require.Len(t, rows, 1)
	assert.Equal(t, ledgerrow.KindMove, rows[0].Kind)
}
