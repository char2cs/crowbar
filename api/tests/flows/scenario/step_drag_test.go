package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestDragValidate(t *testing.T) {
	tests := []struct {
		name    string
		drag    scenario.StepDrag
		wantErr error
	}{
		{name: "both ends", drag: scenario.StepDrag{From: "row", To: "tab"}},
		{name: "no source", drag: scenario.StepDrag{To: "tab"}, wantErr: scenario.ErrMissingField},
		{name: "no target", drag: scenario.StepDrag{From: "row"}, wantErr: scenario.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.drag.Validate(), tc.wantErr)
		})
	}
}
