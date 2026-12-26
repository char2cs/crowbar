package cycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestTreeCycle(t *testing.T) {
	tests := []struct {
		name        string
		failing     string
		wantErr     error
		wantActions []string
	}{
		{
			name:        "creates, renames, reads and deletes the folder",
			wantActions: []string{"home.folder.create", "home.folder.update", "home.file.tree", "home.folder.delete"},
		},
		{
			name:        "a failed rename still deletes the folder",
			failing:     "home.folder.update",
			wantErr:     double.ErrScripted,
			wantActions: []string{"home.folder.create", "home.folder.update", "home.file.tree", "home.folder.delete"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := &double.ScriptedCaller{Answers: map[string]string{"home.folder.create": `{"id":"f1"}`}, Failing: tt.failing}

			err := runCycle("tree")(context.Background(), double.FlowOver(caller))

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantActions, caller.Seen())
		})
	}
}
