package invoke_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestWaitForValidate(t *testing.T) {
	tests := []struct {
		name    string
		wait    invoke.WaitFor
		wantErr error
	}{
		{name: "event with deadline", wait: invoke.WaitFor{Event: "turn.finished", Deadline: time.Second}},
		{name: "exactly with until", wait: invoke.WaitFor{Event: "row", Deadline: time.Second, Until: "synced", Exactly: 1}},
		{name: "exactly without until", wait: invoke.WaitFor{Event: "row", Deadline: time.Second, Exactly: 1}, wantErr: invoke.ErrBadCount},
		{name: "negative exactly", wait: invoke.WaitFor{Event: "row", Deadline: time.Second, Until: "synced", Exactly: -1}, wantErr: invoke.ErrBadCount},
		{name: "until-match without until", wait: invoke.WaitFor{Event: "row", Deadline: time.Second, UntilMatch: map[string]any{"/scope": "a"}}, wantErr: invoke.ErrUntilNeedsEnd},
		{name: "bad until-match pointer", wait: invoke.WaitFor{Event: "row", Deadline: time.Second, Until: "synced", UntilMatch: map[string]any{"scope": "a"}}, wantErr: kind.ErrBadPointer},
		{name: "no event", wait: invoke.WaitFor{Deadline: time.Second}, wantErr: kind.ErrMissingField},
		{name: "no deadline", wait: invoke.WaitFor{Event: "turn.finished"}, wantErr: invoke.ErrNoDeadline},
		{name: "negative deadline", wait: invoke.WaitFor{Event: "turn.finished", Deadline: -time.Second}, wantErr: invoke.ErrNoDeadline},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.wait.Validate(), tc.wantErr)
		})
	}
}
