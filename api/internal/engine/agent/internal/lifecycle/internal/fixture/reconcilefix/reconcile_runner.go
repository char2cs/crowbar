package reconcilefix

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func StartedRow(
	t *testing.T,
	runnerID string,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindRunnerStarted, "", "", ledger.RunnerStarted{RunnerID: runnerID, Provider: "claude"})
	require.NoError(t, err)
	return row
}
