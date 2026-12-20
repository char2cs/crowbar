package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTurnRetirer_RetiringAndForgettingAreHarmlessForAnIdleThread(t *testing.T) {
	w := newWorld(t)
	retirer := agent.NewTurnRetirer(w.agent)

	assert.NotPanics(t, func() {
		retirer.Retire("t1", "r1")
		retirer.ForgetTelemetry(t.Context(), "t1")
	})
	rows, err := retirer.ExitRows(ledger.State{}, "t1", "r1")
	require.NoError(t, err)
	assert.Empty(t, rows)
}
