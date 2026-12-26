package gesture_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestDragValidate(t *testing.T) {
	tests := []struct {
		name    string
		drag    gesture.StepDrag
		wantErr error
	}{
		{name: "both ends", drag: gesture.StepDrag{From: "row", To: "tab"}},
		{name: "no source", drag: gesture.StepDrag{To: "tab"}, wantErr: kind.ErrMissingField},
		{name: "no target", drag: gesture.StepDrag{From: "row"}, wantErr: kind.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.drag.Validate(), tc.wantErr)
		})
	}
}
