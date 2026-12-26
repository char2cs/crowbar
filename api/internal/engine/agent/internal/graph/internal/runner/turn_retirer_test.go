package runner_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type exitingIngest struct {
	calls []string
}

func (e *exitingIngest) Retire(
	_ context.Context,
	chatID string,
	runnerID string,
) {
	e.calls = append(e.calls, "retire "+chatID+" "+runnerID)
}

func (e *exitingIngest) ForgetTelemetry(
	_ context.Context,
	chatID string,
) {
	e.calls = append(e.calls, "forget "+chatID)
}

func (e *exitingIngest) ExitRows(
	ledger.State,
	string,
	string,
) (
	[]ledger.Row,
	error,
) {
	return nil, nil
}

func TestTurnRetirer_RetiringAndForgettingAreHarmlessForAnIdleThread(t *testing.T) {
	ingest := &exitingIngest{}
	retirer := runner.NewTurnRetirer(ingest)

	retirer.Retire("t1", "r1")
	retirer.ForgetTelemetry(t.Context(), "t1")

	rows, err := retirer.ExitRows(ledger.State{}, "t1", "r1")
	require.NoError(t, err)
	assert.Empty(t, rows)
	assert.Equal(t, []string{"retire t1 r1", "forget t1"}, ingest.calls)
}
