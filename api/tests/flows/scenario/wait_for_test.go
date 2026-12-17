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
		{name: "exactly with until", wait: scenario.WaitFor{Event: "row", Deadline: time.Second, Until: "synced", Exactly: 1}},
		{name: "exactly without until", wait: scenario.WaitFor{Event: "row", Deadline: time.Second, Exactly: 1}, wantErr: scenario.ErrBadCount},
		{name: "negative exactly", wait: scenario.WaitFor{Event: "row", Deadline: time.Second, Until: "synced", Exactly: -1}, wantErr: scenario.ErrBadCount},
		{name: "until-match without until", wait: scenario.WaitFor{Event: "row", Deadline: time.Second, UntilMatch: map[string]any{"/scope": "a"}}, wantErr: scenario.ErrUntilNeedsEnd},
		{name: "bad until-match pointer", wait: scenario.WaitFor{Event: "row", Deadline: time.Second, Until: "synced", UntilMatch: map[string]any{"scope": "a"}}, wantErr: scenario.ErrBadPointer},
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
