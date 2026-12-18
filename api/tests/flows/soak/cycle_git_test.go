package soak_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitCycle(t *testing.T) {
	tests := []struct {
		name    string
		failing string
		wantErr error
	}{
		{name: "reads the footer slot and the decorations"},
		{name: "a failed footer still reads the decorations", failing: "git.slot", wantErr: errScripted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := &scriptedCaller{failing: tt.failing}

			err := runCycle("git")(context.Background(), flowOver(caller))

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, []string{"git.slot", "decoration.list"}, caller.seen())
		})
	}
}
