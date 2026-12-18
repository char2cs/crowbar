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

func TestDragTargetsExpandCapturedValues(t *testing.T) {
	tests := []struct {
		name    string
		drag    gesture.StepDrag
		want    string
		wantErr error
	}{
		{name: "both ends", drag: gesture.StepDrag{From: "row-${made}", To: "tab-${made}"}, want: "drag:row-abc:tab-abc"},
		{name: "unresolved source", drag: gesture.StepDrag{From: "row-${absent}", To: "tab"}, wantErr: ledger.ErrUnresolved},
		{name: "unresolved destination", drag: gesture.StepDrag{From: "row", To: "tab-${absent}"}, wantErr: ledger.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			r.Body = `{"data":{"id":"abc"}}`
			steps := []script.Step{{Get: &invoke.Call{Action: "first"}, Capture: map[string]string{"made": "/id"}}, {Drag: &tc.drag}}
			requirePlayed(t, r, steps, tc.wantErr, tc.want)
		})
	}
}

func TestDragWithoutAShellReportsErrNoShell(t *testing.T) {
	step := script.Step{Drag: &gesture.StepDrag{From: "row", To: "tab"}}
	require.ErrorIs(t, double.RunWithoutShell(t, step), desk.ErrNoShell)
}
