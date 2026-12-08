package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestMenuValidate(t *testing.T) {
	tests := []struct {
		name    string
		menu    scenario.StepMenu
		wantErr error
	}{
		{name: "a path", menu: scenario.StepMenu{Path: []string{"Crowbar", "Quit Crowbar"}}},
		{name: "a top level entry", menu: scenario.StepMenu{Path: []string{"Edit"}}},
		{name: "no path", menu: scenario.StepMenu{}, wantErr: scenario.ErrMissingField},
		{name: "a blank entry", menu: scenario.StepMenu{Path: []string{"Crowbar", ""}}, wantErr: scenario.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.menu.Validate(), tc.wantErr)
		})
	}
}
