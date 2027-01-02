package unviewed_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
)

func TestAtRest(t *testing.T) {
	requested := runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"}
	tests := []struct {
		name string
		Rows []ledger.Row
		want bool
	}{
		{name: "empty thread is at rest", want: true},
		{name: "running turn", Rows: unviewed.RunningTurnRows(t, "r1")},
		{name: "a queued message about to go out", Rows: queuedRows(t)},
		{name: "a queued message that is held", Rows: append(queuedRows(t), heldRows(t)...), want: true},
		{name: "queued move", Rows: []ledger.Row{unviewed.MoveRow(t, requested)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st, err := unviewed.StoreWith(t, tc.Rows).State(context.Background(), "t1")
			require.NoError(t, err)
			require.Equal(t, tc.want, unviewed.AtRest(st))
		})
	}
}

func queuedRows(
	t *testing.T,
) []ledger.Row {
	t.Helper()
	rows, err := queue.Add(queue.Message{RequestID: "q1", Text: "next"})
	require.NoError(t, err)
	return rows
}

func heldRows(
	t *testing.T,
) []ledger.Row {
	t.Helper()
	rows, err := queue.Stop(queue.Hold{Reason: "session_lost"})
	require.NoError(t, err)
	return rows
}
