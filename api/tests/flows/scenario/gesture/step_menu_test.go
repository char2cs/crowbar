package gesture_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestMenuValidate(t *testing.T) {
	tests := []struct {
		name    string
		menu    gesture.StepMenu
		wantErr error
	}{
		{name: "a path", menu: gesture.StepMenu{Path: []string{"Crowbar", "Quit Crowbar"}}},
		{name: "a top level entry", menu: gesture.StepMenu{Path: []string{"Edit"}}},
		{name: "no path", menu: gesture.StepMenu{}, wantErr: kind.ErrMissingField},
		{name: "a blank entry", menu: gesture.StepMenu{Path: []string{"Crowbar", ""}}, wantErr: kind.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.menu.Validate(), tc.wantErr)
		})
	}
}
