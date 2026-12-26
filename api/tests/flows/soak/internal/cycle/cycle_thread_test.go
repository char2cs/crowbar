package cycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestThreadCycle(t *testing.T) {
	tests := []struct {
		name        string
		answers     map[string]string
		failing     string
		wantErr     error
		wantActions []string
	}{
		{
			name:        "drives the turn and removes the thread",
			answers:     map[string]string{"home.thread.get": `{"working":false,"title":"count to ten"}`},
			wantActions: []string{"home.thread.create", "home.thread.prompt", "home.thread.get", "home.thread.stop", "home.thread.delete"},
		},
		{
			name:        "a refused prompt still removes the thread",
			failing:     "home.thread.prompt",
			wantErr:     double.ErrScripted,
			wantActions: []string{"home.thread.create", "home.thread.prompt", "home.thread.stop", "home.thread.delete"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := &double.ScriptedCaller{Answers: tt.answers, Failing: tt.failing}

			err := runCycle("thread")(context.Background(), double.FlowOver(caller))

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantActions, caller.Seen())
		})
	}
}
