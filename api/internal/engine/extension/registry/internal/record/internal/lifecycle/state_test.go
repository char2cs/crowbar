package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/lifecycle"
)

func TestState_Moves(t *testing.T) {
	tests := []struct {
		from lifecycle.State
		to   lifecycle.State
		ok   bool
	}{
		{lifecycle.StateOff, lifecycle.StateIdle, true},
		{lifecycle.StateOff, lifecycle.StateRunning, false},
		{lifecycle.StateIdle, lifecycle.StateRunning, true},
		{lifecycle.StateIdle, lifecycle.StateOff, true},
		{lifecycle.StateRunning, lifecycle.StateIdle, true},
		{lifecycle.StateRunning, lifecycle.StateBackoff, true},
		{lifecycle.StateRunning, lifecycle.StateOff, true},
		{lifecycle.StateBackoff, lifecycle.StateIdle, true},
		{lifecycle.StateBackoff, lifecycle.StateCrashed, true},
		{lifecycle.StateBackoff, lifecycle.StateRunning, false},
		{lifecycle.StateCrashed, lifecycle.StateIdle, true},
		{lifecycle.StateCrashed, lifecycle.StateOff, true},
		{lifecycle.StateCrashed, lifecycle.StateRunning, false},
		{lifecycle.StateNeedsNewerCrowbar, lifecycle.StateOff, true},
		{lifecycle.StateNeedsNewerCrowbar, lifecycle.StateIdle, false},
		{lifecycle.StateQueueFailed, lifecycle.StateOff, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+" to "+string(tt.to), func(t *testing.T) {
			assert.Equal(t, tt.ok, tt.from.CanMove(tt.to))
		})
	}
}
