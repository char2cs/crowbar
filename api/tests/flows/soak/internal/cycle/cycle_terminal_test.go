package cycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestTerminalCycle(t *testing.T) {
	tests := []struct {
		name        string
		failing     string
		wantErr     error
		wantActions []string
	}{
		{
			name:        "creates, lists and deletes the session",
			wantActions: []string{"home.terminal.create", "home.terminal.list", "home.terminal.delete"},
		},
		{
			name:        "a failed listing still deletes the session",
			failing:     "home.terminal.list",
			wantErr:     double.ErrScripted,
			wantActions: []string{"home.terminal.create", "home.terminal.list", "home.terminal.delete"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := &double.ScriptedCaller{Answers: map[string]string{"home.terminal.create": `{"sessionId":"s1"}`}, Failing: tt.failing}

			err := runCycle("terminal")(context.Background(), double.FlowOver(caller))

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantActions, caller.Seen())
		})
	}
}
