package touch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
)

func TestClickTargetsExpandCapturedValues(t *testing.T) {
	tests := []struct {
		name    string
		step    script.Step
		want    string
		wantErr error
	}{
		{name: "left click", step: script.Step{Click: &gesture.Click{Target: "row-${made}", Count: 1}}, want: "click:row-abc::1"},
		{name: "right click", step: script.Step{RightClick: "row-${made}"}, want: "click:row-abc:right:0"},
		{name: "unresolved", step: script.Step{Click: &gesture.Click{Target: "row-${absent}"}}, wantErr: ledger.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			r.Body = `{"data":{"id":"abc"}}`
			steps := []script.Step{{Get: &invoke.Call{Action: "first"}, Capture: map[string]string{"made": "/id"}}, tc.step}
			requirePlayed(t, r, steps, tc.wantErr, tc.want)
		})
	}
}

func TestClickWithoutAShellReportsErrNoShell(t *testing.T) {
	step := script.Step{Click: &gesture.Click{Target: "projects-retry"}}
	require.ErrorIs(t, double.RunWithoutShell(t, step), desk.ErrNoShell)
}

func requirePlayed(
	t *testing.T,
	r *double.Rig,
	steps []script.Step,
	wantErr error,
	want string,
) {
	t.Helper()
	require.ErrorIs(t, double.PlaySteps(r, steps), wantErr)
	if wantErr == nil {
		require.Contains(t, r.Ops(), want)
	}
}
