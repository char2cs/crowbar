package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestClickTargetsExpandCapturedValues(t *testing.T) {
	tests := []struct {
		name    string
		step    scenario.Step
		want    string
		wantErr error
	}{
		{name: "left click", step: scenario.Step{Click: &scenario.Click{Target: "row-${made}", Count: 1}}, want: "click:row-abc::1"},
		{name: "right click", step: scenario.Step{RightClick: "row-${made}"}, want: "click:row-abc:right:0"},
		{name: "unresolved", step: scenario.Step{Click: &scenario.Click{Target: "row-${absent}"}}, wantErr: variant.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.body = `{"data":{"id":"abc"}}`
			steps := []scenario.Step{{Get: &scenario.Call{Action: "first"}, Capture: map[string]string{"made": "/id"}}, tc.step}
			requirePlayed(t, r, steps, tc.wantErr, tc.want)
		})
	}
}

func TestClickWithoutAShellReportsErrNoShell(t *testing.T) {
	step := scenario.Step{Click: &scenario.Click{Target: "projects-retry"}}
	require.ErrorIs(t, runWithoutShell(t, step), variant.ErrNoShell)
}

func requirePlayed(
	t *testing.T,
	r *rig,
	steps []scenario.Step,
	wantErr error,
	want string,
) {
	t.Helper()
	require.ErrorIs(t, playSteps(r, steps), wantErr)
	if wantErr == nil {
		require.Contains(t, r.ops(), want)
	}
}
