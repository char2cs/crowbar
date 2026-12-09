package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func moveRow(
	t *testing.T,
	move ledger.Move,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", move)
	require.NoError(t, err)
	return row
}

func TestAtRest(t *testing.T) {
	requested := ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "f1"}
	tests := []struct {
		name string
		rows []ledger.Row
		want bool
	}{
		{name: "empty thread is at rest", want: true},
		{name: "running turn", rows: runningTurnRows(t, "r1")},
		{name: "queued move", rows: []ledger.Row{moveRow(t, requested)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st, err := storeWith(t, tc.rows).State(context.Background(), "t1")
			require.NoError(t, err)
			require.Equal(t, tc.want, lifecycle.AtRest(st))
		})
	}
}
