package unviewed_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/unviewedfix"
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
		{name: "running turn", Rows: haltfix.RunningTurnRows(t, "r1")},
		{name: "queued move", Rows: []ledger.Row{unviewedfix.MoveRow(t, requested)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st, err := haltfix.StoreWith(t, tc.Rows).State(context.Background(), "t1")
			require.NoError(t, err)
			require.Equal(t, tc.want, unviewed.AtRest(st))
		})
	}
}
