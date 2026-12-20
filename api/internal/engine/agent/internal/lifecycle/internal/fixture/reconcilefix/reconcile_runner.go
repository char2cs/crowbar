package reconcilefix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"
)

func StartedRow(
	t *testing.T,
	runnerID string,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindRunnerStarted, "", "", runner.RunnerStarted{RunnerID: runnerID, Provider: "claude"})
	require.NoError(t, err)
	return row
}
