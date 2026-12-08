package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestDragTargetsExpandCapturedValues(t *testing.T) {
	tests := []struct {
		name    string
		drag    scenario.StepDrag
		want    string
		wantErr error
	}{
		{name: "both ends", drag: scenario.StepDrag{From: "row-${made}", To: "tab-${made}"}, want: "drag:row-abc:tab-abc"},
		{name: "unresolved source", drag: scenario.StepDrag{From: "row-${absent}", To: "tab"}, wantErr: variant.ErrUnresolved},
		{name: "unresolved destination", drag: scenario.StepDrag{From: "row", To: "tab-${absent}"}, wantErr: variant.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.body = `{"data":{"id":"abc"}}`
			steps := []scenario.Step{{Get: &scenario.Call{Action: "first"}, Capture: map[string]string{"made": "/id"}}, {Drag: &tc.drag}}
			requirePlayed(t, r, steps, tc.wantErr, tc.want)
		})
	}
}

func TestDragWithoutAShellReportsErrNoShell(t *testing.T) {
	step := scenario.Step{Drag: &scenario.StepDrag{From: "row", To: "tab"}}
	require.ErrorIs(t, runWithoutShell(t, step), variant.ErrNoShell)
}
