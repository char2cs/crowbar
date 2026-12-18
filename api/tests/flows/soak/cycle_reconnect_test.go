package soak_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		{name: "reports a failed reopen", failure: errScripted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := &scriptedCaller{}
			flow := flowOver(caller)
			reopened := 0
			flow.Reconnect = countingReconnect(&reopened, tt.failure)

			err := runCycle("reconnect")(context.Background(), flow)

			require.ErrorIs(t, err, tt.failure)
			assert.Equal(t, 1, reopened)
			assert.Empty(t, caller.seen())
		})
	}
}
