package unviewedfix

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func MoveRow(
	t *testing.T,
	move ledger.Move,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", move)
	require.NoError(t, err)
	return row
}
