package apistate_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apistate"

	"github.com/stretchr/testify/assert"
)

func TestTurnTakeInterrupted(t *testing.T) {
	tests := []struct {
		name            string
		setup           func(*apistate.Turn)
		wantEvent       string
		wantInterrupted bool
	}{
		{"idle turn is not interrupted", func(*apistate.Turn) {}, "", false},
		{"held turn is interrupted", func(tr *apistate.Turn) { tr.Begin("ev"); tr.Hold() }, "ev", true},
		{"cleared turn is not interrupted", func(tr *apistate.Turn) { tr.Begin("ev"); tr.Hold(); tr.Clear() }, "ev", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			turn := apistate.NewTurn()
			tc.setup(turn)

			event, interrupted := turn.TakeInterrupted()
			_, again := turn.TakeInterrupted()

			assert.Equal(t, tc.wantEvent, event)
			assert.Equal(t, tc.wantInterrupted, interrupted)
			assert.False(t, again)
		})
	}
}

func TestTurnLead(t *testing.T) {
	tests := []struct {
		name  string
		spend string
		want  string
	}{
		{"spending the armed lead clears it", "lead", ""},
		{"spending another lead keeps it", "other", "lead"},
		{"spending nothing keeps it", "", "lead"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			turn := apistate.NewTurn()
			turn.ArmLead("lead")

			turn.SpendLead(tc.spend)

			assert.Equal(t, tc.want, turn.Lead())
		})
	}
}
