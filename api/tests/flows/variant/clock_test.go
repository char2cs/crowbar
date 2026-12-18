package variant_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestClockAdvanceReachesEveryClock(t *testing.T) {
	advance := time.Second
	tests := []struct {
		name       string
		shellless  bool
		engineless bool
		wantErr    error
		wantOps    int
	}{
		{name: "engine and shell", wantOps: 2},
		{name: "engine only", shellless: true, wantOps: 1},
		{name: "shell only", engineless: true, wantOps: 1},
		{name: "neither", shellless: true, engineless: true, wantErr: variant.ErrNoShell},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.shellless, r.engineless = tt.shellless, tt.engineless

			err := advanceOn(r, advance)

			require.ErrorIs(t, err, tt.wantErr)
			require.Len(t, advances(r), tt.wantOps)
		})
	}
}

func advanceOn(
	r *rig,
	by time.Duration,
) error {
	job := jobOf(scenario.VariantSteady, []scenario.Step{{ClockAdvance: &by}}, []scenario.Check{{Stream: "x"}})
	return variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job)
}

func advances(
	r *rig,
) []string {
	return slices.DeleteFunc(r.ops(), func(op string) bool { return op != "advance:1s" })
}
