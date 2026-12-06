package scenario_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestWaitForValidate(t *testing.T) {
	tests := []struct {
		name    string
		wait    scenario.WaitFor
		wantErr error
	}{
		{name: "event with deadline", wait: scenario.WaitFor{Event: "turn.finished", Deadline: time.Second}},
		{name: "no event", wait: scenario.WaitFor{Deadline: time.Second}, wantErr: scenario.ErrMissingField},
		{name: "no deadline", wait: scenario.WaitFor{Event: "turn.finished"}, wantErr: scenario.ErrNoDeadline},
		{name: "negative deadline", wait: scenario.WaitFor{Event: "turn.finished", Deadline: -time.Second}, wantErr: scenario.ErrNoDeadline},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.wait.Validate(), tc.wantErr)
		})
	}
}
