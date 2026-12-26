package look_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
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
		{name: "neither", shellless: true, engineless: true, wantErr: desk.ErrNoShell},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := fakerig.New()
			r.Shellless, r.Engineless = tt.shellless, tt.engineless

			err := advanceOn(r, advance)

			require.ErrorIs(t, err, tt.wantErr)
			require.Len(t, advances(r), tt.wantOps)
		})
	}
}

func advanceOn(
	r *fakerig.Rig,
	by time.Duration,
) error {
	job := playbook.Job(condition.VariantSteady, []script.Step{{ClockAdvance: &by}}, []script.Check{{Stream: "x"}})
	return play.NewActor(daemon.V1, r).Execute(context.Background(), job)
}

func advances(
	r *fakerig.Rig,
) []string {
	return slices.DeleteFunc(r.Ops(), func(op string) bool { return op != "advance:1s" })
}
