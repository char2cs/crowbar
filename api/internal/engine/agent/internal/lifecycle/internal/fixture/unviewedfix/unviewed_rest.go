package unviewedfix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"
)

func MoveRow(
	t *testing.T,
	move runner.Move,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", move)
	require.NoError(t, err)
	return row
}
