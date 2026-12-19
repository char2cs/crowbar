package cycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestGitCycle(t *testing.T) {
	tests := []struct {
		name    string
		failing string
		wantErr error
	}{
		{name: "reads the footer slot and the decorations"},
		{name: "a failed footer still reads the decorations", failing: "git.slot", wantErr: double.ErrScripted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := &double.ScriptedCaller{Failing: tt.failing}

			err := runCycle("git")(context.Background(), double.FlowOver(caller))

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, []string{"git.slot", "decoration.list"}, caller.Seen())
		})
	}
}
