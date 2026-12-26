package cycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func countingReconnect(
	reopened *int,
	failure error,
) func(ctx context.Context) error {
	return func(
		context.Context,
	) error {
		*reopened++
		return failure
	}
}

func TestReconnectCycle(t *testing.T) {
	tests := []struct {
		name    string
		failure error
	}{
		{name: "reopens the stream"},
		{name: "reports a failed reopen", failure: double.ErrScripted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := &double.ScriptedCaller{}
			flow := double.FlowOver(caller)
			reopened := 0
			flow.Reconnect = countingReconnect(&reopened, tt.failure)

			err := runCycle("reconnect")(context.Background(), flow)

			require.ErrorIs(t, err, tt.failure)
			assert.Equal(t, 1, reopened)
			assert.Empty(t, caller.Seen())
		})
	}
}
