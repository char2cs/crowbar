package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func TestState_Moves(t *testing.T) {
	tests := []struct {
		from record.State
		to   record.State
		ok   bool
		want record.State
	}{
		{record.StateOff, record.StateIdle, true, record.StateIdle},
		{record.StateOff, record.StateRunning, false, record.StateOff},
		{record.StateIdle, record.StateRunning, true, record.StateRunning},
		{record.StateIdle, record.StateOff, true, record.StateOff},
		{record.StateRunning, record.StateIdle, true, record.StateIdle},
		{record.StateRunning, record.StateBackoff, true, record.StateBackoff},
		{record.StateRunning, record.StateOff, true, record.StateOff},
		{record.StateBackoff, record.StateIdle, true, record.StateIdle},
		{record.StateBackoff, record.StateCrashed, true, record.StateCrashed},
		{record.StateBackoff, record.StateRunning, false, record.StateBackoff},
		{record.StateCrashed, record.StateIdle, true, record.StateIdle},
		{record.StateCrashed, record.StateOff, true, record.StateOff},
		{record.StateCrashed, record.StateRunning, false, record.StateCrashed},
		{record.StateNeedsNewerCrowbar, record.StateOff, true, record.StateOff},
		{record.StateNeedsNewerCrowbar, record.StateIdle, false, record.StateNeedsNewerCrowbar},
		{record.StateQueueFailed, record.StateOff, false, record.StateQueueFailed},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+" to "+string(tt.to), func(t *testing.T) {
			rec := record.Record{State: tt.from}

			err := rec.Move(tt.to)

			assert.Equal(t, tt.ok, err == nil)
			assert.Equal(t, tt.want, rec.State)
		})
	}
}
